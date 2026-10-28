#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"
#include "model_native.glsl"

layout(location=0) in vec3 position;
layout(location=1) in vec3 normal;
layout(location=5) in ivec4 joints;
layout(set=0,binding=5,std430) readonly buffer SamplePage { uint words[]; } samplePage;
layout(set=0,binding=6,std430) readonly buffer OriginalUV { uint words[]; } originalUV;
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
    diffuse=vec4(modelLighting(n,color.rgb),color.a);
    uv0=pointAt(draw.offsets.z,vec3(originalAt(draw.uv.x),0.0)).xy;
    uv1=pointAt(draw.offsets.w,vec3(originalAt(draw.uv.y),0.0)).xy;
    fog=(draw.skin.w&2u)!=0u?environmentFog(world):1.0;
    gl_Position=frame.vp*vec4(world,1.0);
    // 只替换非有限位置顶点；保原索引，不声称混合好坏triangle整体裁除。
    if(any(isnan(world)) || any(isinf(world)) || any(isnan(gl_Position)) || any(isinf(gl_Position))) gl_Position=vec4(0.0,0.0,2.0,1.0);
    gl_PointSize=1.0;
}
