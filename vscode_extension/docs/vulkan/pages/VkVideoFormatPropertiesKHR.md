[**VkVideoFormatPropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatPropertiesKHR.html) — Structure enumerating the video image formats

The `VkVideoFormatPropertiesKHR` structure is defined as:

```c
// Provided by VK_KHR_video_queue
typedef struct VkVideoFormatPropertiesKHR {
    VkStructureType sType;
    void* pNext;
    VkFormat format;
    VkComponentMapping componentMapping;
    VkImageCreateFlags imageCreateFlags;
    VkImageType imageType;
    VkImageTiling imageTiling;
    VkImageUsageFlags imageUsageFlags;
} VkVideoFormatPropertiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `format` is a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) that specifies the format that **can** be used with the specified video profiles and image usages.
- `componentMapping` defines the color channel order used for the format. `format` along with `componentMapping` describe how the color channels are ordered when producing video decoder output or are expected to be ordered in video encoder input, when applicable. If the `format` reported does not require component swizzling then all members of `componentMapping` will be set to [VK\_COMPONENT\_SWIZZLE\_IDENTITY](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html).
- `imageCreateFlags` is a bitmask of [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) specifying the supported image creation flags for the format.
- `imageType` is a [VkImageType](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) that specifies the image type the format **can** be used with.
- `imageTiling` is a [VkImageTiling](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html) that specifies the image tiling the format **can** be used with.
- `imageUsageFlags` is a bitmask of [VkImageUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifying the supported image usage flags for the format.

## Description

Only create flags representable in [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) are returned in `imageCreateFlags`. If the `pNext` chain includes a [VkImageCreateFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags2CreateInfoKHR.html) structure, all create flags are returned in [VkImageCreateFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags2CreateInfoKHR.html)::`flags`.

Only usage flags representable in [VkImageUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) are returned in `imageUsageFlags`. If the `pNext` chain includes a [VkImageUsageFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags2CreateInfoKHR.html) structure, all usage flags are returned in [VkImageUsageFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags2CreateInfoKHR.html)::`usage`.

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkComponentMapping](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentMapping.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkImageCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags.html), [VkImageTiling](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html), [VkImageType](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html), [VkImageUsageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPhysicalDeviceVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoFormatPropertiesKHR.html)
