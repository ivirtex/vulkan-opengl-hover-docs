[**VkVideoEncodeH265SessionParametersFeedbackInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersFeedbackInfoKHR.html) — Structure providing feedback about the requested H.265 video session parameters

The `VkVideoEncodeH265SessionParametersFeedbackInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_h265
typedef struct VkVideoEncodeH265SessionParametersFeedbackInfoKHR {
    VkStructureType sType;
    void* pNext;
    VkBool32 hasStdVPSOverrides;
    VkBool32 hasStdSPSOverrides;
    VkBool32 hasStdPPSOverrides;
} VkVideoEncodeH265SessionParametersFeedbackInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `hasStdVPSOverrides` indicates whether any of the parameters of the requested [H.265 video parameter set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-vps), if one was requested via [VkVideoEncodeH265SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersGetInfoKHR.html)::`writeStdVPS`, were [overridden](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-overrides) by the implementation.
- `hasStdSPSOverrides` indicates whether any of the parameters of the requested [H.265 sequence parameter set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-sps), if one was requested via [VkVideoEncodeH265SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersGetInfoKHR.html)::`writeStdSPS`, were [overridden](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-overrides) by the implementation.
- `hasStdPPSOverrides` indicates whether any of the parameters of the requested [H.265 picture parameter set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-pps), if one was requested via [VkVideoEncodeH265SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersGetInfoKHR.html)::`writeStdPPS`, were [overridden](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-overrides) by the implementation.

## See Also

[VK\_KHR\_video\_encode\_h265](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_h265.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
