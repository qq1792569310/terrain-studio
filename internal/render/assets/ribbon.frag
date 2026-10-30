#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"
layout(set=0,binding=1) uniform sampler2D image;
layout(location=0) in vec2 ribbonUV;
layout(location=1) in vec4 ribbonColor;
layout(location=2) in float ribbonFog;
layout(location=0) out vec4 color;
layout(push_constant) uniform RibbonDraw {uvec4 material;uvec4 textureState;} ribbon;
void main() {
    precise vec4 result=ribbonColor;
    if(ribbon.textureState.x!=0u) result=clamp(texture(image,ribbonUV,uintBitsToFloat(0xbf004189u))*result,0.0,1.0);
    precise float alphaByte=result.a*255.0;
    if(ribbon.material.y<=255u && alphaByte<float(ribbon.material.y)) discard;
    float fog=environmentFragmentFog(ribbonFog,gl_FragCoord.z,gl_FragCoord.w,(ribbon.material.z&2u)!=0u);
    color=vec4(mix(frame.fogColor.rgb,result.rgb,fog),result.a);
}
