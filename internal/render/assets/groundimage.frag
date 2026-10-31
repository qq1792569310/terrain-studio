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
    // 网格外圈UV线性外推；V3只画图像矩形内部，不把边缘texel拉成一圈框。
    if(uv.x<0.0 || uv.x>1.0 || uv.y<0.0 || uv.y>1.0) discard;
    // R84动态splat：params.z=1时world[2]为图集子矩形(u0,v0,du,dv)；静态image不改。
    vec2 sampleUV=draw.params.z>0.5?draw.world[2].xy+uv*draw.world[2].zw:uv;
    vec4 pixel=texture(texture0,sampleUV)*color*draw.tint;
    if(pixel.a<draw.params.y) discard;
    float fog=environmentFragmentFog(fogFactor,gl_FragCoord.z,gl_FragCoord.w,true);
    // 加性混合的雾向黑色收敛，避免把雾色当成额外亮度叠加。
    vec3 fogColor=draw.params.w>0.5?vec3(0.0):frame.fogColor.rgb;
    outputColor=vec4(mix(fogColor,pixel.rgb,fog),pixel.a);
}
