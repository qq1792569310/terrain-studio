#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"

layout(push_constant) uniform Draw { uvec4 state; uvec4 material; } draw;
layout(set=0,binding=1) uniform sampler2D texture0;
layout(location=0) in vec2 uv;
layout(location=1) in vec4 diffuse;
layout(location=2) in float fog;
layout(location=0) out vec4 color;

void main() {
    vec4 result=diffuse;
    if(draw.state.z==1u) result*=texture(texture0,uv,uintBitsToFloat(0xbf004189u));
    precise float alphaCode=result.a*255.0;
    if(alphaCode<float(draw.material.y)) discard;
    float factor=environmentFragmentFog(fog,gl_FragCoord.z,gl_FragCoord.w,(draw.state.x&2u)!=0u);
    color=vec4(mix(frame.fogColor.rgb,result.rgb,factor),result.a);
}
