[**VkVideoCapabilitiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html) — Structure describing general video capabilities for a video profile

The `VkVideoCapabilitiesKHR` structure is defined as:

```c
// Provided by VK_KHR_video_queue
typedef struct VkVideoCapabilitiesKHR {
    VkStructureType sType;
    void* pNext;
    VkVideoCapabilityFlagsKHR flags;
    VkDeviceSize minBitstreamBufferOffsetAlignment;
    VkDeviceSize minBitstreamBufferSizeAlignment;
    VkExtent2D pictureAccessGranularity;
    VkExtent2D minCodedExtent;
    VkExtent2D maxCodedExtent;
    uint32_t maxDpbSlots;
    uint32_t maxActiveReferencePictures;
    VkExtensionProperties stdHeaderVersion;
} VkVideoCapabilitiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkVideoCapabilityFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilityFlagBitsKHR.html) specifying capability flags.
- `minBitstreamBufferOffsetAlignment` is the minimum alignment for bitstream buffer offsets.
- `minBitstreamBufferSizeAlignment` is the minimum alignment for bitstream buffer range sizes.
- `pictureAccessGranularity` is the granularity at which image access to video picture resources happens.
- `minCodedExtent` is the minimum width and height of the coded frames.
- `maxCodedExtent` is the maximum width and height of the coded frames.
- `maxDpbSlots` is the maximum number of [DPB slots](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-slot) supported by a single video session.
- `maxActiveReferencePictures` is the maximum number of [active reference pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#active-reference-pictures) a single video coding operation **can** use.
- `stdHeaderVersion` is a [VkExtensionProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtensionProperties.html) structure reporting the Video Std header name and version supported for the video profile.

## Description

> It is common for video compression standards to allow using all reference pictures associated with active DPB slots as active reference pictures, hence for video decode profiles the values returned in `maxDpbSlots` and `maxActiveReferencePictures` are often equal. Similarly, in case of video decode profiles supporting field pictures the value of `maxActiveReferencePictures` often equals `maxDpbSlots` × 2.

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkExtensionProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtensionProperties.html), [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoCapabilityFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilityFlagsKHR.html), [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html)
