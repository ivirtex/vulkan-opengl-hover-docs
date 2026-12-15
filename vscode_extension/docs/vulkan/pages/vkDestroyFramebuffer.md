[**vkDestroyFramebuffer**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyFramebuffer.html) — Destroy a framebuffer object

To destroy a framebuffer, call:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_VERSION_1_0
void vkDestroyFramebuffer(
    VkDevice                                    device,
    VkFramebuffer                               framebuffer,
    const VkAllocationCallbacks*                pAllocator);
```

## Parameters

- `device` is the logical device that destroys the framebuffer.
- `framebuffer` is the handle of the framebuffer to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

### Valid Usage

- All submitted commands that refer to `framebuffer` **must** have completed execution
- If `VkAllocationCallbacks` were provided when `framebuffer` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `framebuffer` was created, `pAllocator` **must** be `NULL`

### Host Synchronization

- Host access to `framebuffer` **must** be externally synchronized

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkFramebuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebuffer.html)
