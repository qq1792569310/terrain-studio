#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"
#define LOCAL_LIGHT_BINDING 7
#include "local_light.glsl"

layout(location=0) in vec3 inPosition;
layout(location=1) in vec3 inNormal;
layout(location=3) in vec2 inUV;
layout(location=4) in vec4 inColor;
layout(location=0) out vec2 waterUV;
layout(location=1) out vec4 waterColor;
layout(location=2) out vec3 waterPosition;
layout(location=3) out float waterFog;
layout(push_constant) uniform WaterPush { vec4 offset; uvec4 state; } water;

void main() {
    vec3 position=inPosition+vec3(0.0,water.offset.z,0.0);
    waterPosition=position;
    waterUV=inUV+water.offset.xy;
    vec3 light=vec3(1.0);
    if(water.state.y!=0u && frame.settings.z>=0.5) {
        light=frame.unitAmbient.rgb;
        for(int i=0;i<int(frame.settings.y);i++)
            light+=frame.unitDiffuse[i].rgb*max(dot(vec3(0.0,1.0,0.0),-frame.unitDirection[i].xyz),0.0);
        // 原sub_6F737960绘制前按所在chunk设灯（R89d）：state.w为chunk灯序行word，法线同DNC取朝上。
        light+=chunkLocalLight(position,vec3(0.0,1.0,0.0),water.state.w);
    }
    // 原顶点色先乘未限幅灯和再clamp；alpha不经过DNC。
    waterColor=vec4(clamp(inColor.rgb*light,0.0,1.0),inColor.a);
    waterFog=environmentFog(position);
    gl_Position=frame.vp*vec4(position,1.0);
}
