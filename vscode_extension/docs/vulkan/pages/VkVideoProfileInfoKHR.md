[**VkVideoProfileInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html) — Structure specifying a video profile

The `VkVideoProfileInfoKHR` structure is defined as follows:

```c
// Provided by VK_KHR_video_queue
typedef struct VkVideoProfileInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkVideoCodecOperationFlagBitsKHR videoCodecOperation;
    VkVideoChromaSubsamplingFlagsKHR chromaSubsampling;
    VkVideoComponentBitDepthFlagsKHR lumaBitDepth;
    VkVideoComponentBitDepthFlagsKHR chromaBitDepth;
} VkVideoProfileInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `videoCodecOperation` is a [VkVideoCodecOperationFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html) value specifying a video codec operation.
- `chromaSubsampling` is a bitmask of [VkVideoChromaSubsamplingFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoChromaSubsamplingFlagBitsKHR.html) specifying video chroma subsampling information.
- `lumaBitDepth` is a bitmask of [VkVideoComponentBitDepthFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoComponentBitDepthFlagBitsKHR.html) specifying video luma bit depth information.
- `chromaBitDepth` is a bitmask of [VkVideoComponentBitDepthFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoComponentBitDepthFlagBitsKHR.html) specifying video chroma bit depth information.

## Description

Video profiles are provided as input to video capability queries such as [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) or [vkGetPhysicalDeviceVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoFormatPropertiesKHR.html), as well as when creating resources to be used by video coding operations such as images, buffers, query pools, and video sessions.

The full description of a video profile is specified by an instance of this structure, and the codec-specific and auxiliary structures provided in its `pNext` chain.

When this structure is specified as an input parameter to [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html), or through the `pProfiles` member of a [VkVideoProfileListInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileListInfoKHR.html) structure in the `pNext` chain of the input parameter of a query command such as [vkGetPhysicalDeviceVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoFormatPropertiesKHR.html) or [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html), the following error codes indicate specific causes of the failure of the query operation:

- [VK\_ERROR\_VIDEO\_PICTURE\_LAYOUT\_NOT\_SUPPORTED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) specifies that the requested video picture layout (e.g. through the `pictureLayout` member of a [VkVideoDecodeH264ProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264ProfileInfoKHR.html) structure included in the `pNext` chain of `VkVideoProfileInfoKHR`) is not supported.
- [VK\_ERROR\_VIDEO\_PROFILE\_OPERATION\_NOT\_SUPPORTED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) specifies that a video profile operation specified by `videoCodecOperation` is not supported.
- [VK\_ERROR\_VIDEO\_PROFILE\_FORMAT\_NOT\_SUPPORTED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) specifies that video format parameters specified by `chromaSubsampling`, `lumaBitDepth`, or `chromaBitDepth` are not supported.
- [VK\_ERROR\_VIDEO\_PROFILE\_CODEC\_NOT\_SUPPORTED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) specifies that the codec-specific parameters corresponding to the video codec operation are not supported.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html#_description)

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkPhysicalDeviceVideoEncodeQualityLevelInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoEncodeQualityLevelInfoKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoChromaSubsamplingFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoChromaSubsamplingFlagsKHR.html), [VkVideoCodecOperationFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html), [VkVideoComponentBitDepthFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoComponentBitDepthFlagsKHR.html), [VkVideoProfileListInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileListInfoKHR.html), [VkVideoSessionCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateInfoKHR.html), [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html)
