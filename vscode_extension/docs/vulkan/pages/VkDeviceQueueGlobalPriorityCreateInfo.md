[**VkDeviceQueueGlobalPriorityCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueGlobalPriorityCreateInfo.html) — Specify a system wide priority

Queues **can** be created with a system-wide priority by adding a `VkDeviceQueueGlobalPriorityCreateInfo` structure to the `pNext` chain of [VkDeviceQueueCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateInfo.html).

The `VkDeviceQueueGlobalPriorityCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkDeviceQueueGlobalPriorityCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkQueueGlobalPriority globalPriority;
} VkDeviceQueueGlobalPriorityCreateInfo;
```

```c
// Provided by VK_KHR_global_priority
// Equivalent to VkDeviceQueueGlobalPriorityCreateInfo
typedef VkDeviceQueueGlobalPriorityCreateInfo VkDeviceQueueGlobalPriorityCreateInfoKHR;
```

```c
// Provided by VK_EXT_global_priority
// Equivalent to VkDeviceQueueGlobalPriorityCreateInfo
typedef VkDeviceQueueGlobalPriorityCreateInfo VkDeviceQueueGlobalPriorityCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `globalPriority` is the system-wide priority associated to these queues as specified by [VkQueueGlobalPriority](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriority.html).

## Description

Queues created without specifying `VkDeviceQueueGlobalPriorityCreateInfo` will default to [VK\_QUEUE\_GLOBAL\_PRIORITY\_MEDIUM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html).

## See Also

[VK\_EXT\_global\_priority](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_global_priority.html), [VK\_KHR\_global\_priority](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_global_priority.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkQueueGlobalPriority](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriority.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
