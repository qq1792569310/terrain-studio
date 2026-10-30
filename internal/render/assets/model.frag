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
    float bias=uintBitsToFloat(0xbf004189u);
    vec4 result=diffuse;
    if(draw.material.z!=0u) result=textureStage(draw.material.z,texture(texture0,uv0,bias),result);
    if(draw.material.w!=0u) result=textureStage(draw.material.w,texture(texture1,uv1,bias),result);
    // 原AlphaRef是整数；乘精确255回该数值域，避免ref乘近似倒数将192阈值抬高一ULP。
    precise float alphaCode=result.a*255.0;
    if(draw.material.y<=255u && alphaCode<float(draw.material.y)) discard;
    float factor=environmentFragmentFog(fog,gl_FragCoord.z,gl_FragCoord.w,(draw.skin.w&2u)!=0u);
    color=vec4(mix(frame.fogColor.rgb,result.rgb,factor),result.a);
}
