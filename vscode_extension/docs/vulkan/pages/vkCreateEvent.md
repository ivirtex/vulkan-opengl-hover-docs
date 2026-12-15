[**vkCreateEvent**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateEvent.html) — Create a new event object

To create an event, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkCreateEvent(
    VkDevice device,
    const VkEventCreateInfo* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkEvent* pEvent);
```

## Parameters

- `device` is the logical device that creates the event.
- `pCreateInfo` is a pointer to a [VkEventCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateInfo.html) structure containing information about how the event is to be created.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pEvent` is a pointer to a handle in which the resulting event object is returned.

## Description

When created, the event object is in the unsignaled state.

### Valid Usage

- `device` **must** support at least one queue family with one of the [VK\_QUEUE\_VIDEO\_ENCODE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html), [VK\_QUEUE\_VIDEO\_DECODE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html), [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html), or [VK\_QUEUE\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) capabilities

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html), [VkEventCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateInfo.html)
