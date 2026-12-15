[**vkSetDeviceMemoryPriorityEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetDeviceMemoryPriorityEXT.html) — Change a memory allocation priority

To modify the priority of an existing memory allocation, call:

```c
// Provided by VK_EXT_pageable_device_local_memory
void vkSetDeviceMemoryPriorityEXT(
    VkDevice device,
    VkDeviceMemory memory,
    float priority);
```

## Parameters

- `device` is the logical device that owns the memory.
- `memory` is the [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) object to which the new priority will be applied.
- `priority` is a floating-point value between `0` and `1`, indicating the priority of the allocation relative to other memory allocations. Larger values are higher priority. The granularity of the priorities is implementation-dependent.

## Description

Memory allocations with higher priority **may** be more likely to stay in device-local memory when the system is under memory pressure.

### Valid Usage

- `priority` **must** be between `0` and `1`, inclusive

## See Also

[VK\_EXT\_pageable\_device\_local\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_pageable_device_local_memory.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html)
