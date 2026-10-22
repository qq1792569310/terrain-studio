#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"
layout(push_constant) uniform Draw { mat4 world; vec4 tint; vec4 params; } draw;
layout(location=0) in vec3 Position;
layout(location=1) in vec3 Normal;
layout(location=3) in vec2 UV0;
layout(location=4) in vec4 Color;
layout(location=0) out vec2 uv;
layout(location=1) out vec4 color;
layout(location=2) out float fogFactor;
layout(location=3) out vec4 backColor;
void main() {
    vec4 worldPosition=draw.world*vec4(Position,1.0);
    gl_Position=frame.vp*worldPosition;
    mat3 m=mat3(draw.world);
    vec3 n=cross(m[1],m[2])*Normal.x+cross(m[2],m[0])*Normal.y+cross(m[0],m[1])*Normal.z;
    if(determinant(m)<0.0)n=-n;
    n=dot(n,n)>1e-16?normalize(n):vec3(0.0,1.0,0.0);
    vec4 sourceColor=Color*draw.tint;
    color=vec4(sourceColor.rgb*dncLight(n,true,draw.params.z>0.5),sourceColor.a);
    backColor=vec4(sourceColor.rgb*dncLight(-n,true,draw.params.z>0.5),sourceColor.a);
    uv=UV0;
    // 此处仅模型additive使用已知Unfogged域，不向水或地表外推。
    fogFactor=draw.params.w>=2.0?1.0:environmentFog(worldPosition.xyz);
}
