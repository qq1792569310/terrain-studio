#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"
layout(set=0,binding=1) uniform sampler2D texture0;
layout(push_constant) uniform Draw { mat4 world; vec4 tint; vec4 params; } draw;
layout(location=0) in vec2 uv;
layout(location=1) in vec4 color;
layout(location=2) in float fogFactor;
layout(location=3) in vec4 backColor;
layout(location=0) out vec4 outputColor;
void main() {
    bool twoSided=mod(draw.params.w,2.0)>0.5;
    vec4 pixel=texture(texture0,uv)*(twoSided&&!gl_FrontFacing?backColor:color);
    pixel.a*=draw.params.x;
    if(draw.params.y>=0.0 && pixel.a<draw.params.y)discard;
    outputColor=vec4(mix(frame.fogColor.rgb,pixel.rgb,fogFactor),pixel.a);
}
