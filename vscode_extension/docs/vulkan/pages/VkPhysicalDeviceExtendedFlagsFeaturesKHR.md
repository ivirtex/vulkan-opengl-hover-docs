[**VkPhysicalDeviceExtendedFlagsFeaturesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExtendedFlagsFeaturesKHR.html) — Structure describing whether the implementation supports extended flags functionality

The `VkPhysicalDeviceExtendedFlagsFeaturesKHR` structure is defined as:

```c
// Provided by VK_KHR_extended_flags
typedef struct VkPhysicalDeviceExtendedFlagsFeaturesKHR {
    VkStructureType sType;
    void* pNext;
    VkBool32 extendedFlags;
} VkPhysicalDeviceExtendedFlagsFeaturesKHR;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `extendedFlags` indicates that the implementation supports the following:
- [VkFormatProperties4KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties4KHR.html), extending [VkFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html), and corresponding [VkFormatFeatureFlagBits4KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits4KHR.html) and [VkFormatFeatureFlags4KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlags4KHR.html) types providing up to 64 new format feature flags.
- [VkImageCreateFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags2CreateInfoKHR.html), extending structures passed to image create and query functions, and corresponding [VkImageCreateFlagBits2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) and [VkImageCreateFlags2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags2KHR.html) types providing up to 32 new image create flags.
- [VkImageUsageFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags2CreateInfoKHR.html), extending structures passed to image create and query functions, and corresponding [VkImageUsageFlagBits2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits2KHR.html) and [VkImageUsageFlags2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags2KHR.html) types providing up to 32 new image usage flags.
- The [VkPipelineCreateFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlags2CreateInfoKHR.html), [VkPipelineCreateFlags2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlags2KHR.html), [VkPipelineCreateFlagBits2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html), [VkBufferUsageFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags2CreateInfoKHR.html), [VkBufferUsageFlags2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags2KHR.html), and [VkBufferUsageFlagBits2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) types originally introduced by [VK\_KHR\_maintenance5](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance5.html).

## Description

If the `VkPhysicalDeviceExtendedFlagsFeaturesKHR` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceExtendedFlagsFeaturesKHR`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_KHR\_extended\_flags](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_extended_flags.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
