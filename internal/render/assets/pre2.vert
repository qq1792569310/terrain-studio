#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"
#define LOCAL_LIGHT_BINDING 7
#include "local_light.glsl"
layout(set=0,binding=8,std140) uniform FXView {mat4 inverseView;} fxView;
layout(location=0) in vec3 inPosition;
layout(location=1) in vec3 inNormal;
layout(location=3) in vec2 inUV;
layout(location=4) in vec4 inColor;
layout(location=0) out vec2 particleUV;
layout(location=1) out vec4 particleColor;
layout(location=2) out float particleFog;
layout(push_constant) uniform PRE2Push {mat4 projection;uvec4 state;vec4 normalWorld;uvec4 localSlots;} particle;

void main() {
    particleUV=inUV;
    precise vec3 light=vec3(1.0);
    if((particle.state.y&1u)!=0u && frame.settings.z>=0.5) {
        light=frame.unitAmbient.rgb;
        for(int i=0;i<int(frame.settings.y);i++)
            light+=frame.unitDiffuse[i].rgb*max(dot(particle.normalWorld.xyz,-frame.unitDirection[i].xyz),0.0);
        if(particle.state.z!=0u) {
            vec3 worldPosition=(fxView.inverseView*vec4(inPosition,1.0)).xyz;
            light+=localLight(worldPosition,particle.normalWorld.xyz,particle.localSlots,particle.state.z);
        }
    }
    precise vec3 rgb=inColor.rgb*light;
    for(int c=0;c<3;c++) if(inColor[c]==0.0) rgb[c]=0.0;
    particleColor=vec4(clamp(rgb,0.0,1.0),inColor.a);
    // 原quad已在VIEW域，正常量(0,0,1)由冻结相机转到现Unit灯域。
    particleFog=(particle.state.y&2u)!=0u?environmentFogDepth(abs(inPosition.z)):1.0;
    gl_Position=particle.projection*vec4(inPosition,1.0);
    // 原NaN保在quad/摘要；仅逐坏顶点替换，不能推出混合好坏triangle整体裁除。
    if(any(isnan(inPosition)) || any(isinf(inPosition)) || any(isnan(gl_Position)) || any(isinf(gl_Position))) gl_Position=vec4(0.0,0.0,2.0,1.0);
}
