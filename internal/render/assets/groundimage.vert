#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"
#define LOCAL_LIGHT_BINDING 7
#include "local_light.glsl"
// R89：贴地图专用vertex；光照、局部灯与雾同terrain.vert，另透传顶点alpha。
// 普通贴地图与动态splat顶点色恒为白，结果同terrain.vert；水面第二张影子在alpha携该角点水面alpha。
layout(push_constant) uniform Draw { mat4 world; vec4 tint; vec4 params; } draw;
layout(location=0) in vec3 Position;
layout(location=1) in vec3 Normal;
layout(location=3) in vec2 UV0;
layout(location=4) in vec4 Color;
layout(location=0) out vec2 uv;
layout(location=1) out vec4 color;
layout(location=2) out float fogFactor;
void main() {
    gl_Position=frame.vp*vec4(Position,1.0);
    uv=UV0;
    vec3 light=dncLight(Normal,false,false);
    uint count=floatBitsToUint(draw.world[1][0]);
    if(count!=0u && frame.settings.z>=0.5) {
        uvec4 slots=uvec4(floatBitsToUint(draw.world[0][0]),floatBitsToUint(draw.world[0][1]),floatBitsToUint(draw.world[0][2]),floatBitsToUint(draw.world[0][3]));
        light=clamp(light+localLight(Position,Normal,slots,count),0.0,1.0);
    }
    color=vec4(light,Color.a);
    fogFactor=environmentFog(Position);
}
