[**VkVideoDecodeAV1InlineSessionParametersInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeAV1InlineSessionParametersInfoKHR.html) — Structure specifies inline AV1 decoder parameter set information

The `VkVideoDecodeAV1InlineSessionParametersInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_decode_av1 with VK_KHR_video_maintenance2
typedef struct VkVideoDecodeAV1InlineSessionParametersInfoKHR {
    VkStructureType sType;
    const void* pNext;
    const StdVideoAV1SequenceHeader* pStdSequenceHeader;
} VkVideoDecodeAV1InlineSessionParametersInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pStdSequenceHeader` is `NULL` or a pointer to an instance of the `StdVideoAV1SequenceHeader` structure describing the [active AV1 sequence header](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-av1-active-sequence-header).

## Description

If `pStdSequenceHeader` is not `NULL`, the issued video decode operations will use the specified sequence header parameters instead of the active sequence header being sourced from the bound video session parameters object.

## See Also

[VK\_KHR\_video\_decode\_av1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_decode_av1.html), [VK\_KHR\_video\_maintenance2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_maintenance2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
