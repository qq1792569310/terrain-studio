#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"
#include "model_native.glsl"

layout(location=0) in vec3 position;
layout(location=1) in vec3 normal;
layout(location=5) in ivec4 joints;
layout(set=0,binding=5,std430) readonly buffer SamplePage { uint words[]; } samplePage;
layout(set=0,binding=6,std430) readonly buffer OriginalUV { uint words[]; } originalUV;
#define LOCAL_LIGHT_BINDING 7
#include "local_light.glsl"
layout(location=0) out vec2 uv0;
layout(location=1) out vec2 uv1;
layout(location=2) out vec4 diffuse;
layout(location=3) out float fog;

vec3 columnAt(uint offset) {return vec3(uintBitsToFloat(samplePage.words[offset]),uintBitsToFloat(samplePage.words[offset+1u]),uintBitsToFloat(samplePage.words[offset+2u]));}
vec3 linearAt(uint offset,vec3 value) {
    precise vec3 result=columnAt(offset)*value.x;
    result+=columnAt(offset+3u)*value.y;
    result+=columnAt(offset+6u)*value.z;
    return result;
}
vec3 pointAt(uint offset,vec3 value) {precise vec3 result=linearAt(offset,value);result+=columnAt(offset+9u);return result;}
vec2 originalAt(uint offset) {uint at=offset+uint(gl_VertexIndex)*2u;return vec2(uintBitsToFloat(originalUV.words[at]),uintBitsToFloat(originalUV.words[at+1u]));}

// 有局部灯时与modelLighting同门同序，局部项并入同一光和后再乘材质；无灯分支不进入此路径。
vec3 modelLightingLocal(vec3 n,vec3 material,vec3 local) {
    if(draw.source.x!=0u || (draw.skin.w&1u)==0u) return material;
    vec3 light=frame.unitAmbient.rgb;
    for(int i=0;i<int(frame.settings.y);i++) light+=frame.unitDiffuse[i].rgb*max(dot(n,-frame.unitDirection[i].xyz),0.0);
    vec3 result=material*(light+local);
    for(int c=0;c<3;c++) if(material[c]==0.0) result[c]=0.0;
    return clamp(result,0.0,1.0);
}

void main() {
    uint group=draw.skin.x==3u?uint(joints.x):0u;
    uint at=draw.offsets.x+group*12u;
    precise vec3 world=pointAt(at,position);
    precise vec3 n=linearAt(draw.skin.x==3u?at:draw.offsets.y,normal);
    if(draw.skin.z!=0u) {
        float magnitude=max(max(abs(n.x),abs(n.y)),abs(n.z));
        // 非零有限normal避免dot平方上溢；零向量严格保持零。
        if(magnitude>0.0) {n/=magnitude;n*=inversesqrt(dot(n,n));}
    }
    world=world.xzy;n=n.xzy;
    vec4 color=packedColor(draw.material.x);
    // source.w=局部灯数，reserved=8个16位灯表索引（render.appendNativeModels）。
    if(draw.source.w!=0u) diffuse=vec4(modelLightingLocal(n,color.rgb,localLight(world,n,draw.reserved,draw.source.w)),color.a);
    else diffuse=vec4(modelLighting(n,color.rgb),color.a);
    uv0=pointAt(draw.offsets.z,vec3(originalAt(draw.uv.x),0.0)).xy;
    uv1=pointAt(draw.offsets.w,vec3(originalAt(draw.uv.y),0.0)).xy;
    fog=(draw.skin.w&2u)!=0u?environmentFog(world):1.0;
    gl_Position=frame.vp*vec4(world,1.0);
    // 只替换非有限位置顶点；保原索引，不声称混合好坏triangle整体裁除。
    if(any(isnan(world)) || any(isinf(world)) || any(isnan(gl_Position)) || any(isinf(gl_Position))) gl_Position=vec4(0.0,0.0,2.0,1.0);
    gl_PointSize=1.0;
}
