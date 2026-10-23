// 模型专用96B原状态与自有冻结页；地表uniform布局和shader保持不变。
layout(push_constant) uniform NativeDraw { uvec4 offsets; uvec4 material; uvec4 skin; uvec4 uv; uvec4 source; uvec4 reserved; } draw;

const float byteScale=uintBitsToFloat(0x3b808081u);
vec4 packedColor(uint p) {return vec4(float((p>>16)&255u),float((p>>8)&255u),float(p&255u),float(p>>24))*byteScale;}

// MATERIAL源：全局ambient采用明确profile黑色，DNC各灯Ambient仍参与。
vec3 modelLighting(vec3 n,vec3 material) {
    if(draw.source.x!=0u || (draw.skin.w&1u)==0u) return material;
    precise vec3 light=frame.unitAmbient.rgb;
    for(int i=0;i<int(frame.settings.y);i++) {
        precise float amount=max(dot(n,-frame.unitDirection[i].xyz),0.0);
        light+=frame.unitDiffuse[i].rgb*amount;
    }
    vec3 result=material*light;
    // 输入非负；有限极大灯累加溢出时，零材质仍精确为零，不能0*Inf污染输出。
    for(int c=0;c<3;c++) if(material[c]==0.0) result[c]=0.0;
    return clamp(result,0.0,1.0);
}

vec4 textureStage(uint mode,vec4 texel,vec4 current) {
    if(mode==0u) return current;
    if(mode==1u) return clamp(texel*current,0.0,1.0);
    if(mode==2u) return vec4(clamp(texel.rgb*texel.a+current.rgb*(1.0-texel.a),0.0,1.0),current.a);
    if(mode==3u) return vec4(clamp(texel.rgb+current.rgb,0.0,1.0),current.a);
    if(mode==4u) return clamp(2.0*texel*current,0.0,1.0);
    return current;
}
