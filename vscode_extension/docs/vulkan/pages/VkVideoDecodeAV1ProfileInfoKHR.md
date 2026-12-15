[**VkVideoDecodeAV1ProfileInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeAV1ProfileInfoKHR.html) — Structure specifying AV1 decode profile

A video profile supporting AV1 video decode operations is specified by setting [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html)::`videoCodecOperation` to [VK\_VIDEO\_CODEC\_OPERATION\_DECODE\_AV1\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html) and adding a `VkVideoDecodeAV1ProfileInfoKHR` structure to the [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html)::`pNext` chain.

The `VkVideoDecodeAV1ProfileInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_decode_av1
typedef struct VkVideoDecodeAV1ProfileInfoKHR {
    VkStructureType sType;
    const void* pNext;
    StdVideoAV1Profile stdProfile;
    VkBool32 filmGrainSupport;
} VkVideoDecodeAV1ProfileInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `stdProfile` is a `StdVideoAV1Profile` value specifying the AV1 codec profile, as defined in section A.2 of the [AV1 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aomedia-av1).
- `filmGrainSupport` specifies whether AV1 film grain, as defined in section 7.8.3 of the [AV1 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aomedia-av1), **can** be used with the video profile. When this member is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), video session objects created against the video profile will be able to decode pictures that have [film grain](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-av1-film-grain) enabled.

## Description

> Enabling `filmGrainSupport` **may** increase the memory requirements of video sessions and/or video picture resources on some implementations.

## See Also

[VK\_KHR\_video\_decode\_av1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_decode_av1.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
