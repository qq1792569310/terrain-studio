#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"
layout(set=0,binding=1) uniform sampler2D texture0;
layout(push_constant) uniform Draw { mat4 world; vec4 tint; vec4 params; } draw;
layout(location=0) in vec2 uv;
layout(location=1) in vec4 color;
layout(location=2) in float fogFactor;
layout(location=0) out vec4 outputColor;
void main() {
    // 物理sampler bias为零；一致隐式导数域内保原BF004189位值。
    vec4 pixel=texture(texture0,uv,uintBitsToFloat(0xBF004189u))*color;
    // 原GEQUAL4：等号片元仍写颜色和深度。
    if(pixel.a<draw.params.y) discard;
    float fog=environmentFragmentFog(fogFactor,gl_FragCoord.z,gl_FragCoord.w,true);
    outputColor=vec4(mix(frame.fogColor.rgb,pixel.rgb,fog),pixel.a);
}
