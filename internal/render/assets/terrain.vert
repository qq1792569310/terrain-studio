#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"
layout(push_constant) uniform Draw { mat4 world; vec4 tint; vec4 params; } draw;
layout(location=0) in vec3 Position;
layout(location=1) in vec3 Normal;
layout(location=3) in vec2 UV0;
layout(location=0) out vec2 uv;
layout(location=1) out vec4 color;
layout(location=2) out float fogFactor;
void main() {
    gl_Position=frame.vp*vec4(Position,1.0);
    uv=UV0;
    // 固定功能地形光在顶点求值后插值，不逐fragment重算法线光照。
    color=vec4(dncLight(Normal,false,false),1.0);
    fogFactor=environmentFog(Position);
}
