#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"
#define LOCAL_LIGHT_BINDING 7
#include "local_light.glsl"
layout(location=0) in vec3 position;
layout(location=1) in vec3 normal;
layout(location=3) in vec2 uv;
layout(location=0) out vec2 ribbonUV;
layout(location=1) out vec4 ribbonColor;
layout(location=2) out float ribbonFog;
layout(push_constant) uniform RibbonDraw {uvec4 material;uvec4 textureState;uvec4 localSlots;} ribbon;
void main() {
    uint p=ribbon.material.x;
    precise vec4 packed=vec4(float((p>>16)&255u),float((p>>8)&255u),float(p&255u),float(p>>24))*uintBitsToFloat(0x3b808081u);
    precise vec3 rgb=packed.rgb;
    // 原缺normal源(0,1,0)一次换轴；WORLD已在出生点消费，不再乘节点矩阵。
    if(ribbon.material.w==0u && (ribbon.material.z&1u)!=0u && frame.settings.z>=0.5) {
        precise vec3 light=frame.unitAmbient.rgb;
        for(int i=0;i<int(frame.settings.y);i++) light+=frame.unitDiffuse[i].rgb*max(dot(normal,-frame.unitDirection[i].xyz),0.0);
        if(ribbon.textureState.z!=0u) light+=localLight(position,normal,ribbon.localSlots,ribbon.textureState.z);
        rgb=packed.rgb*light;
        for(int c=0;c<3;c++) if(packed[c]==0.0) rgb[c]=0.0;
    }
    ribbonColor=vec4(clamp(rgb,0.0,1.0),packed.a);
    ribbonUV=uv;
    ribbonFog=(ribbon.material.z&2u)!=0u?environmentFog(position):1.0;
    gl_Position=frame.vp*vec4(position,1.0);
    // 保完整slot与WORD索引；逐非有限位置顶点替换，不改变相邻有限draw。
    if(any(isnan(position)) || any(isinf(position)) || any(isnan(gl_Position)) || any(isinf(gl_Position))) gl_Position=vec4(0.0,0.0,2.0,1.0);
}
