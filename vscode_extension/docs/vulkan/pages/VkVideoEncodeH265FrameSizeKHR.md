[**VkVideoEncodeH265FrameSizeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265FrameSizeKHR.html) — Structure describing frame size values per H.265 picture type

The `VkVideoEncodeH265FrameSizeKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_h265
typedef struct VkVideoEncodeH265FrameSizeKHR {
    uint32_t frameISize;
    uint32_t framePSize;
    uint32_t frameBSize;
} VkVideoEncodeH265FrameSizeKHR;
```

## Members

- `frameISize` is the size in bytes to be used for [I frames](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-i-pic).
- `framePSize` is the size in bytes to be used for [P frames](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-p-pic).
- `frameBSize` is the size in bytes to be used for [B frames](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-b-pic).

## See Also

[VK\_KHR\_video\_encode\_h265](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_h265.html), [VkVideoEncodeH265RateControlLayerInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265RateControlLayerInfoKHR.html)
