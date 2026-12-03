cbuffer SampleCoordinate : register(b0) {
    uint2 coordinate;
};

Texture2D<float> sceneDepth : register(t0);
RWTexture2D<float> sampleResult : register(u0);

[numthreads(1, 1, 1)]
void depth_main() {
    sampleResult[uint2(0, 0)] = sceneDepth.Load(int3(coordinate, 0));
}
