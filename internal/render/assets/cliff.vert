#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"
#define LOCAL_LIGHT_BINDING 7
#include "local_light.glsl"

layout(push_constant) uniform Draw { uvec4 state; uvec4 material; } draw;
layout(location=0) in vec3 position;
layout(location=1) in vec3 normal;
layout(location=3) in vec2 textureUV;
layout(location=0) out vec2 uv;
layout(location=1) out vec4 diffuse;
layout(location=2) out float fog;

void main() {
    vec4 color=vec4(float((draw.state.y>>16u)&255u),float((draw.state.y>>8u)&255u),float(draw.state.y&255u),float(draw.state.y>>24u))/255.0;
    vec3 light=vec3(1.0);
    if((draw.state.x&1u)!=0u && frame.settings.z>=0.5) {
        light=frame.terrainAmbient.rgb;
        for(int i=0;i<int(frame.settings.x);i++) light+=frame.terrainDiffuse[i].rgb*max(dot(normal,-frame.terrainDirection[i].xyz),0.0);
        // 所在chunk的局部灯：state.w／material.w各两个16位(灯序+1)，0为空（render.cliffLightWords）。
        uvec4 slots=uvec4(0u);
        uint count=0u;
        for(uint i=0u;i<4u;i++) {
            uint value=((i<2u?draw.state.w:draw.material.w)>>(16u*(i&1u)))&0xffffu;
            if(value==0u) break;
            slots[i>>1u]|=(value-1u)<<(16u*(i&1u));
            count++;
        }
        // 与地表同在材质乘之前并入光和；D3D固定功能先求和、乘材质后再夹。
        if(count!=0u) light+=localLight(position,normal,slots,count);
    }
    // 原normal已经由唯一数学核给出；不能再归一，RGB先乘材质后限幅。
    diffuse=vec4(clamp(light*color.rgb,0.0,1.0),color.a);
    uv=textureUV;
    fog=(draw.state.x&2u)!=0u?environmentFog(position):1.0;
    gl_Position=frame.vp*vec4(position,1.0);
    gl_PointSize=1.0;
}
