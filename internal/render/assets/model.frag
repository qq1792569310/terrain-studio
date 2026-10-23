#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"
#include "model_native.glsl"

layout(set=0,binding=1) uniform sampler2D texture0;
layout(set=0,binding=2) uniform sampler2D texture1;
layout(set=0,binding=3) uniform sampler2D unusedTexture2;
layout(set=0,binding=4) uniform sampler2D unusedTexture3;
layout(location=0) in vec2 uv0;
layout(location=1) in vec2 uv1;
layout(location=2) in vec4 diffuse;
layout(location=3) in float fog;
layout(location=0) out vec4 color;

void main() {
    const float bias=uintBitsToFloat(0xbf004189u);
    vec4 result=diffuse;
    if(draw.material.z!=0u) result=textureStage(draw.material.z,texture(texture0,uv0,bias),result);
    if(draw.material.w!=0u) result=textureStage(draw.material.w,texture(texture1,uv1,bias),result);
    if(draw.material.y<=255u && result.a<float(draw.material.y)*byteScale) discard;
    color=vec4(mix(frame.fogColor.rgb,result.rgb,fog),result.a);
}
