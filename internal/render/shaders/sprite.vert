#version 450 core
layout(push_constant, std430) uniform SpriteParameters {
    vec2 size;
    float scale;
    int maskMode;
    vec4 clipCircle;
    int grayMode;
    int reverseZ;
} params;
#define screen params.size
#define pixelScale params.scale
#define masked params.maskMode
#define circle params.clipCircle.xyz
#define grayscale params.grayMode
#define reversedDepth params.reverseZ
layout(location=0) in vec2 pos;
layout(location=1) in vec2 uv;
layout(location=2) in vec4 color;
layout(location=3) in vec2 labelState;
layout(location=0) out vec2 vUV;
layout(location=1) out vec4 vColor;
layout(location=2) flat out vec2 vLabelState;
layout(location=4) in uint textureSlot;
layout(location=3) flat out uint vTextureSlot;
void main() {
	vTextureSlot = textureSlot;
	vUV = uv;
	vColor = color;
	vLabelState = labelState;
	gl_Position = vec4(pos.x / screen.x * 2.0 - 1.0, 1.0 - pos.y / screen.y * 2.0, 0.0, 1.0);
}
