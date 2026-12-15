[**vkDestroyEvent**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyEvent.html) — Destroy an event object

To destroy an event, call:

```c
// Provided by VK_VERSION_1_0
void vkDestroyEvent(
    VkDevice device,
    VkEvent event,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the event.
- `event` is the handle of the event to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

### Valid Usage

- All submitted commands that refer to `event` **must** have completed execution
- If `VkAllocationCallbacks` were provided when `event` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `event` was created, `pAllocator` **must** be `NULL`

### Host Synchronization

- Host access to `event` **must** be externally synchronized

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html)
