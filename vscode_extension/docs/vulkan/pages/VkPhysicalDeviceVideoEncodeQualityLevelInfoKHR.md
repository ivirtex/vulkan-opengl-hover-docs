[**VkPhysicalDeviceVideoEncodeQualityLevelInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoEncodeQualityLevelInfoKHR.html) — Structure describing the video encode profile and quality level to query properties for

The `VkPhysicalDeviceVideoEncodeQualityLevelInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_queue
typedef struct VkPhysicalDeviceVideoEncodeQualityLevelInfoKHR {
    VkStructureType sType;
    const void* pNext;
    const VkVideoProfileInfoKHR* pVideoProfile;
    uint32_t qualityLevel;
} VkPhysicalDeviceVideoEncodeQualityLevelInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pVideoProfile` is a pointer to a [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html) structure specifying the video profile to query the video encode quality level properties for.
- `qualityLevel` is the video encode quality level to query properties for.

### Valid Usage

- `pVideoProfile` **must** be a [supported video profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-profile-support)
- `pVideoProfile->videoCodecOperation` **must** specify an encode operation
- `qualityLevel` **must** be less than [VkVideoEncodeCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeCapabilitiesKHR.html)::`maxQualityLevels`, as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) for the video profile specified in `pVideoProfile`

## See Also

[VK\_KHR\_video\_encode\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_queue.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html), [vkGetPhysicalDeviceVideoEncodeQualityLevelPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoEncodeQualityLevelPropertiesKHR.html)
