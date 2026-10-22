#version 450
layout(set=0,binding=0) uniform Camera { mat4 vp; } camera;
layout(push_constant) uniform Draw { mat4 world; vec4 tint; vec4 params; } draw;
layout(location=0) in vec3 Position;
layout(location=1) in vec3 Normal;
layout(location=2) in vec4 Tangent;
layout(location=3) in vec2 UV0;
layout(location=4) in vec4 Color;
layout(location=5) in ivec4 JointIds;
layout(location=6) in vec4 JointWeights;
layout(location=0) out vec2 uv0;
layout(location=1) out vec4 uv12;
layout(location=2) out vec2 uv3;
layout(location=3) flat out uint mask;
layout(location=4) out vec3 normal;
void main() {
    gl_Position=camera.vp*vec4(Position,1.0);
    uv0=UV0;uv12=Tangent;uv3=JointWeights.xy;mask=uint(JointIds.x);normal=Normal;
}
