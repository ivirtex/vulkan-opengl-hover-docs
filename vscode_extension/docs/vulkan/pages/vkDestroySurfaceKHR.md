[**vkDestroySurfaceKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroySurfaceKHR.html) — Destroy a VkSurfaceKHR object

To destroy a `VkSurfaceKHR` object, call:

```c
// Provided by VK_KHR_surface
void vkDestroySurfaceKHR(
    VkInstance instance,
    VkSurfaceKHR surface,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `instance` is the instance used to create the surface.
- `surface` is the surface to destroy.
- `pAllocator` is the allocator used for host memory allocated for the surface object when there is no more specific allocator available (see [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation)).

## Description

Destroying a `VkSurfaceKHR` merely severs the connection between Vulkan and the native surface, and does not imply destroying the native surface, closing a window, or similar behavior.

### Valid Usage

- All `VkSwapchainKHR` objects created for `surface` **must** have been destroyed prior to destroying `surface`
- If `VkAllocationCallbacks` were provided when `surface` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `surface` was created, `pAllocator` **must** be `NULL`

### Host Synchronization

- Host access to `surface` **must** be externally synchronized

## See Also

[VK\_KHR\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_surface.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html), [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html)
