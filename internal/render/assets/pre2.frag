#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"
layout(set=0,binding=1) uniform sampler2D image;
layout(location=0) in vec2 particleUV;
layout(location=1) in vec4 particleColor;
layout(location=2) in float particleFog;
layout(location=0) out vec4 outColor;
layout(push_constant) uniform PRE2Push {mat4 projection;uvec4 state;vec4 normalWorld;} particle;
void main() {
    precise vec4 color=texture(image,particleUV,uintBitsToFloat(0xbf004189u))*particleColor;
    precise float alphaByte=color.a*255.0;
    if(alphaByte<float(particle.state.x)) discard;
    outColor=vec4(mix(frame.fogColor.rgb,color.rgb,particleFog),color.a);
}
