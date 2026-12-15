[**VkVideoDecodeVP9ProfileInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeVP9ProfileInfoKHR.html) — Structure specifying VP9 decode profile

A video profile supporting VP9 video decode operations is specified by setting [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html)::`videoCodecOperation` to [VK\_VIDEO\_CODEC\_OPERATION\_DECODE\_VP9\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html) and adding a `VkVideoDecodeVP9ProfileInfoKHR` structure to the [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html)::`pNext` chain.

The `VkVideoDecodeVP9ProfileInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_decode_vp9
typedef struct VkVideoDecodeVP9ProfileInfoKHR {
    VkStructureType sType;
    const void* pNext;
    StdVideoVP9Profile stdProfile;
} VkVideoDecodeVP9ProfileInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `stdProfile` is a `StdVideoVP9Profile` value specifying the VP9 codec profile, as defined in section 7.2 of the [VP9 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#google-vp9).

## See Also

[VK\_KHR\_video\_decode\_vp9](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_decode_vp9.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
