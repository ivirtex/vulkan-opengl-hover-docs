[**VkVideoDecodeH265InlineSessionParametersInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH265InlineSessionParametersInfoKHR.html) — Structure specifies inline H.265 decoder parameter set information

The `VkVideoDecodeH265InlineSessionParametersInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_decode_h265 with VK_KHR_video_maintenance2
typedef struct VkVideoDecodeH265InlineSessionParametersInfoKHR {
    VkStructureType sType;
    const void* pNext;
    const StdVideoH265VideoParameterSet* pStdVPS;
    const StdVideoH265SequenceParameterSet* pStdSPS;
    const StdVideoH265PictureParameterSet* pStdPPS;
} VkVideoDecodeH265InlineSessionParametersInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pStdVPS` is `NULL` or a pointer to an instance of the `StdVideoH265VideoParameterSet` structure describing the [active H.265 VPS](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-h265-active-vps).
- `pStdSPS` is `NULL` or a pointer to an instance of the `StdVideoH265SequenceParameterSet` structure describing the [active H.265 SPS](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-h265-active-sps).
- `pStdPPS` is `NULL` or a pointer to an instance of the `StdVideoH265PictureParameterSet` structure describing the [active H.265 PPS](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-h265-active-pps).

## Description

If `pStdVPS`, `pStdSPS`, or `pStdPPS` is not `NULL`, the issued video decode operations will use the parameter sets specified by them, respectively, instead of the corresponding active parameter sets being sourced from the bound video session parameters object.

## See Also

[VK\_KHR\_video\_decode\_h265](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_decode_h265.html), [VK\_KHR\_video\_maintenance2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_maintenance2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
