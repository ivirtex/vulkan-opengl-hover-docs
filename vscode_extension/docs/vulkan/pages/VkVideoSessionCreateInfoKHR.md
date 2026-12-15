[**VkVideoSessionCreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateInfoKHR.html) — Structure specifying parameters of a newly created video session

The [VkVideoSessionCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateInfoKHR.html) structure is defined as:

```c
// Provided by VK_KHR_video_queue
typedef struct VkVideoSessionCreateInfoKHR {
    VkStructureType sType;
    const void* pNext;
    uint32_t queueFamilyIndex;
    VkVideoSessionCreateFlagsKHR flags;
    const VkVideoProfileInfoKHR* pVideoProfile;
    VkFormat pictureFormat;
    VkExtent2D maxCodedExtent;
    VkFormat referencePictureFormat;
    uint32_t maxDpbSlots;
    uint32_t maxActiveReferencePictures;
    const VkExtensionProperties* pStdHeaderVersion;
} VkVideoSessionCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `queueFamilyIndex` is the index of the queue family the created video session will be used with.
- `flags` is a bitmask of [VkVideoSessionCreateFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html) specifying creation flags.
- `pVideoProfile` is a pointer to a [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html) structure specifying the video profile the created video session will be used with.
- `pictureFormat` is the image format the created video session will be used with. If `pVideoProfile->videoCodecOperation` specifies a decode operation, then `pictureFormat` is the image format of [decode output pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-output-picture) usable with the created video session. If `pVideoProfile->videoCodecOperation` specifies an encode operation, then `pictureFormat` is the image format of [encode input pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-input-picture) usable with the created video session.
- `maxCodedExtent` is the maximum width and height of the coded frames the created video session will be used with.
- `referencePictureFormat` is the image format of [reference pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reference-picture) stored in the [DPB](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb) the created video session will be used with.
- `maxDpbSlots` is the maximum number of [DPB Slots](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-slot) that **can** be used with the created video session.
- `maxActiveReferencePictures` is the maximum number of [active reference pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#active-reference-pictures) that **can** be used in a single video coding operation using the created video session.
- `pStdHeaderVersion` is a pointer to a [VkExtensionProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtensionProperties.html) structure requesting the Video Std header version to use for the `videoCodecOperation` specified in `pVideoProfile`.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateInfoKHR.html#_description)

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkExtensionProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtensionProperties.html), [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html), [VkVideoSessionCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagsKHR.html), [vkCreateVideoSessionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateVideoSessionKHR.html)
