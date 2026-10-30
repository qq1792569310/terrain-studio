#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"
layout(set=0,binding=1) uniform sampler2D shadeTexture;
layout(location=0) in vec2 uv;
layout(location=1) in vec4 color;
layout(location=2) in float fogFactor;
layout(location=0) out vec4 outputColor;
void main() {
    vec4 pixel=texture(shadeTexture,uv)*color;
    if(pixel.a<4.0/255.0) discard;
    // 独立mode2混合；RGBA未预乘，不能把shade只当乘黑系数。
    float fog=environmentFragmentFog(fogFactor,gl_FragCoord.z,gl_FragCoord.w,true);
    outputColor=vec4(mix(frame.fogColor.rgb,pixel.rgb,fog),pixel.a);
}
