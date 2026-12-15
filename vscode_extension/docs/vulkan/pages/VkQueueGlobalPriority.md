[**VkQueueGlobalPriority**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriority.html) — Values specifying a system-wide queue priority

Possible values of [VkDeviceQueueGlobalPriorityCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueGlobalPriorityCreateInfo.html)::`globalPriority`, specifying a system-wide priority level are:

```c
// Provided by VK_VERSION_1_4
typedef enum VkQueueGlobalPriority {
    VK_QUEUE_GLOBAL_PRIORITY_LOW = 128,
    VK_QUEUE_GLOBAL_PRIORITY_MEDIUM = 256,
    VK_QUEUE_GLOBAL_PRIORITY_HIGH = 512,
    VK_QUEUE_GLOBAL_PRIORITY_REALTIME = 1024,
  // Provided by VK_EXT_global_priority
    VK_QUEUE_GLOBAL_PRIORITY_LOW_EXT = VK_QUEUE_GLOBAL_PRIORITY_LOW,
  // Provided by VK_EXT_global_priority
    VK_QUEUE_GLOBAL_PRIORITY_MEDIUM_EXT = VK_QUEUE_GLOBAL_PRIORITY_MEDIUM,
  // Provided by VK_EXT_global_priority
    VK_QUEUE_GLOBAL_PRIORITY_HIGH_EXT = VK_QUEUE_GLOBAL_PRIORITY_HIGH,
  // Provided by VK_EXT_global_priority
    VK_QUEUE_GLOBAL_PRIORITY_REALTIME_EXT = VK_QUEUE_GLOBAL_PRIORITY_REALTIME,
  // Provided by VK_KHR_global_priority
    VK_QUEUE_GLOBAL_PRIORITY_LOW_KHR = VK_QUEUE_GLOBAL_PRIORITY_LOW,
  // Provided by VK_KHR_global_priority
    VK_QUEUE_GLOBAL_PRIORITY_MEDIUM_KHR = VK_QUEUE_GLOBAL_PRIORITY_MEDIUM,
  // Provided by VK_KHR_global_priority
    VK_QUEUE_GLOBAL_PRIORITY_HIGH_KHR = VK_QUEUE_GLOBAL_PRIORITY_HIGH,
  // Provided by VK_KHR_global_priority
    VK_QUEUE_GLOBAL_PRIORITY_REALTIME_KHR = VK_QUEUE_GLOBAL_PRIORITY_REALTIME,
} VkQueueGlobalPriority;
```

```c
// Provided by VK_KHR_global_priority
// Equivalent to VkQueueGlobalPriority
typedef VkQueueGlobalPriority VkQueueGlobalPriorityKHR;
```

```c
// Provided by VK_EXT_global_priority
// Equivalent to VkQueueGlobalPriority
typedef VkQueueGlobalPriority VkQueueGlobalPriorityEXT;
```

## Description

Priority values are sorted in ascending order. A comparison operation on the enum values can be used to determine the priority order.

- [VK\_QUEUE\_GLOBAL\_PRIORITY\_LOW](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html) is below the system default. Useful for non-interactive tasks.
- [VK\_QUEUE\_GLOBAL\_PRIORITY\_MEDIUM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html) is the system default priority.
- [VK\_QUEUE\_GLOBAL\_PRIORITY\_HIGH](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html) is above the system default.
- [VK\_QUEUE\_GLOBAL\_PRIORITY\_REALTIME](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html) is the highest priority. Useful for critical tasks.

## See Also

[VK\_EXT\_global\_priority](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_global_priority.html), [VK\_KHR\_global\_priority](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_global_priority.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkDeviceQueueGlobalPriorityCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueGlobalPriorityCreateInfo.html), [VkQueueFamilyGlobalPriorityProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyGlobalPriorityProperties.html)
