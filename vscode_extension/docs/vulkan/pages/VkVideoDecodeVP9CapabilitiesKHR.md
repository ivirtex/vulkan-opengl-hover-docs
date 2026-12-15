[**VkVideoDecodeVP9CapabilitiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeVP9CapabilitiesKHR.html) — Structure describing VP9 decode capabilities

When calling [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) to query the capabilities for a [VP9 decode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-vp9-profile), the [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html)::`pNext` chain **must** include a `VkVideoDecodeVP9CapabilitiesKHR` structure that will be filled with the profile-specific capabilities.

The `VkVideoDecodeVP9CapabilitiesKHR` structure is defined as:

```c
// Provided by VK_KHR_video_decode_vp9
typedef struct VkVideoDecodeVP9CapabilitiesKHR {
    VkStructureType sType;
    void* pNext;
    StdVideoVP9Level maxLevel;
} VkVideoDecodeVP9CapabilitiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maxLevel` is a `StdVideoVP9Level` value specifying the maximum VP9 level supported by the profile, as defined in section A.1 of the [VP9 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#google-vp9).

## See Also

[VK\_KHR\_video\_decode\_vp9](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_decode_vp9.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
