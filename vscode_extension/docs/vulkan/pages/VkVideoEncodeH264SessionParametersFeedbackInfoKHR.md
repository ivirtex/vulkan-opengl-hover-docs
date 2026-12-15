[**VkVideoEncodeH264SessionParametersFeedbackInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264SessionParametersFeedbackInfoKHR.html) — Structure providing feedback about the requested H.264 video session parameters

The `VkVideoEncodeH264SessionParametersFeedbackInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_h264
typedef struct VkVideoEncodeH264SessionParametersFeedbackInfoKHR {
    VkStructureType sType;
    void* pNext;
    VkBool32 hasStdSPSOverrides;
    VkBool32 hasStdPPSOverrides;
} VkVideoEncodeH264SessionParametersFeedbackInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `hasStdSPSOverrides` indicates whether any of the parameters of the requested [H.264 sequence parameter set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-sps), if one was requested via [VkVideoEncodeH264SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264SessionParametersGetInfoKHR.html)::`writeStdSPS`, were [overridden](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-overrides) by the implementation.
- `hasStdPPSOverrides` indicates whether any of the parameters of the requested [H.264 picture parameter set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-pps), if one was requested via [VkVideoEncodeH264SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264SessionParametersGetInfoKHR.html)::`writeStdPPS`, were [overridden](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-overrides) by the implementation.

## See Also

[VK\_KHR\_video\_encode\_h264](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_h264.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
