[**VkQueueFamilyGlobalPriorityProperties**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyGlobalPriorityProperties.html) — Return structure for queue family global priority information query

The [VkQueueFamilyGlobalPriorityProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyGlobalPriorityProperties.html) structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkQueueFamilyGlobalPriorityProperties {
    VkStructureType sType;
    void* pNext;
    uint32_t priorityCount;
    VkQueueGlobalPriority priorities[VK_MAX_GLOBAL_PRIORITY_SIZE];
} VkQueueFamilyGlobalPriorityProperties;
```

```c
// Provided by VK_KHR_global_priority
// Equivalent to VkQueueFamilyGlobalPriorityProperties
typedef VkQueueFamilyGlobalPriorityProperties VkQueueFamilyGlobalPriorityPropertiesKHR;
```

```c
// Provided by VK_EXT_global_priority_query
// Equivalent to VkQueueFamilyGlobalPriorityProperties
typedef VkQueueFamilyGlobalPriorityProperties VkQueueFamilyGlobalPriorityPropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `priorityCount` is the number of supported global queue priorities in this queue family, and it **must** be greater than 0.
- `priorities` is an array of [VK\_MAX\_GLOBAL\_PRIORITY\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_GLOBAL_PRIORITY_SIZE.html) [VkQueueGlobalPriority](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriority.html) enums representing all supported global queue priorities in this queue family. The first `priorityCount` elements of the array will be valid.

## Description

If the `VkQueueFamilyGlobalPriorityProperties` structure is included in the `pNext` chain of the [VkQueueFamilyProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyProperties2.html) structure passed to [vkGetPhysicalDeviceQueueFamilyProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyProperties2.html), it is filled in with the list of supported global queue priorities for the indicated family.

The valid elements of `priorities` **must** not contain any duplicate values.

The valid elements of `priorities` **must** be a continuous sequence of [VkQueueGlobalPriority](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriority.html) enums in ascending order.

> For example, returning `priorityCount` as 3 with supported `priorities` as [VK\_QUEUE\_GLOBAL\_PRIORITY\_LOW](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html), [VK\_QUEUE\_GLOBAL\_PRIORITY\_MEDIUM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html) and [VK\_QUEUE\_GLOBAL\_PRIORITY\_REALTIME](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html) is not allowed.

## See Also

[VK\_EXT\_global\_priority\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_global_priority_query.html), [VK\_KHR\_global\_priority](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_global_priority.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkQueueGlobalPriority](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriority.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
