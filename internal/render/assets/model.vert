#version 450
layout(set=0,binding=0) uniform Camera { mat4 vp; } camera;
layout(push_constant) uniform Draw { mat4 world; vec4 tint; vec4 params; } draw;
layout(location=0) in vec3 Position;
layout(location=1) in vec3 Normal;
layout(location=3) in vec2 UV0;
layout(location=4) in vec4 Color;
layout(location=0) out vec2 uv;
layout(location=1) out vec4 color;
layout(location=2) out vec3 normal;
void main() {
    gl_Position=camera.vp*draw.world*vec4(Position,1.0);
    uv=UV0; color=Color*draw.tint;
    mat3 m=mat3(draw.world);
    vec3 n=cross(m[1],m[2])*Normal.x+cross(m[2],m[0])*Normal.y+cross(m[0],m[1])*Normal.z;
    if(determinant(m)<0.0)n=-n;
    normal=dot(n,n)>1e-16?normalize(n):vec3(0.0,1.0,0.0);
}
