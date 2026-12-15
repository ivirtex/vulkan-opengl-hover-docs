[**VkQueueFamilyQueryResultStatusPropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyQueryResultStatusPropertiesKHR.html) — Structure specifying support for result status query

The [VkQueueFamilyQueryResultStatusPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyQueryResultStatusPropertiesKHR.html) structure is defined as:

```c
// Provided by VK_KHR_video_queue
typedef struct VkQueueFamilyQueryResultStatusPropertiesKHR {
    VkStructureType sType;
    void* pNext;
    VkBool32 queryResultStatusSupport;
} VkQueueFamilyQueryResultStatusPropertiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `queryResultStatusSupport` reports [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) if query type [VK\_QUERY\_TYPE\_RESULT\_STATUS\_ONLY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) and use of [VK\_QUERY\_RESULT\_WITH\_STATUS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) are supported.

## Description

If this structure is included in the `pNext` chain of the [VkQueueFamilyProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyProperties2.html) structure passed to [vkGetPhysicalDeviceQueueFamilyProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyProperties2.html), then it is filled with information about whether [result status queries](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-result-status-only) are supported by the specified queue family.

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
