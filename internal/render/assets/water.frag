#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"

layout(set=0,binding=1) uniform sampler2D waterTexture;
layout(location=0) in vec2 waterUV;
layout(location=1) in vec4 waterColor;
layout(location=2) in vec3 waterPosition;
layout(location=3) in float waterFog;
layout(location=0) out vec4 outputColor;
layout(push_constant) uniform WaterPush { vec4 offset; uvec4 state; } water;

void main() {
    vec4 color=texture(waterTexture,waterUV)*waterColor;
    // 回到精确整数AlphaRef域；不量化、不加epsilon，不重复模型ref192的1ULP错误。
    precise float alphaByte=color.a*255.0;
    if(water.state.x<=255u && alphaByte<float(water.state.x)) discard;
    float fog=environmentFragmentFog(waterFog,gl_FragCoord.z,gl_FragCoord.w,true);
    color.rgb=mix(frame.fogColor.rgb,color.rgb,fog);
    outputColor=color;
}
