[**VkVideoEncodeH265QpKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265QpKHR.html) — Structure describing H.265 QP values per picture type

The `VkVideoEncodeH265QpKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_h265
typedef struct VkVideoEncodeH265QpKHR {
    int32_t qpI;
    int32_t qpP;
    int32_t qpB;
} VkVideoEncodeH265QpKHR;
```

## Members

- `qpI` is the QP to be used for [I pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-i-pic).
- `qpP` is the QP to be used for [P pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-p-pic).
- `qpB` is the QP to be used for [B pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-b-pic).

## See Also

[VK\_KHR\_video\_encode\_h265](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_h265.html), [VkVideoEncodeH265QualityLevelPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265QualityLevelPropertiesKHR.html), [VkVideoEncodeH265RateControlLayerInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265RateControlLayerInfoKHR.html)
