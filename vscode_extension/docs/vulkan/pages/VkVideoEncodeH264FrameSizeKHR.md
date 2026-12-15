[**VkVideoEncodeH264FrameSizeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264FrameSizeKHR.html) — Structure describing frame size values per H.264 picture type

The `VkVideoEncodeH264FrameSizeKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_h264
typedef struct VkVideoEncodeH264FrameSizeKHR {
    uint32_t frameISize;
    uint32_t framePSize;
    uint32_t frameBSize;
} VkVideoEncodeH264FrameSizeKHR;
```

## Members

- `frameISize` is the size in bytes to be used for [I pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-i-pic).
- `framePSize` is the size in bytes to be used for [P pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-p-pic).
- `frameBSize` is the size in bytes to be used for [B pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-b-pic).

## See Also

[VK\_KHR\_video\_encode\_h264](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_h264.html), [VkVideoEncodeH264RateControlLayerInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlLayerInfoKHR.html)
