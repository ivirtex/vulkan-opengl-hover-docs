[**vkCreateMetalSurfaceEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateMetalSurfaceEXT.html) — Create a VkSurfaceKHR object for CAMetalLayer

To create a `VkSurfaceKHR` object for a [CAMetalLayer](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html), call:

```c
// Provided by VK_EXT_metal_surface
VkResult vkCreateMetalSurfaceEXT(
    VkInstance instance,
    const VkMetalSurfaceCreateInfoEXT* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkSurfaceKHR* pSurface);
```

## Parameters

- `instance` is the instance with which to associate the surface.
- `pCreateInfo` is a pointer to a [VkMetalSurfaceCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMetalSurfaceCreateInfoEXT.html) structure specifying parameters affecting the creation of the surface object.
- `pAllocator` is the allocator used for host memory allocated for the surface object when there is no more specific allocator available (see [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation)).
- `pSurface` is a pointer to a [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) handle in which the created surface object is returned.

## Description

If successful, `vkCreateMetalSurfaceEXT` increments the [CAMetalLayer](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html)’s reference count, and `vkDestroySurfaceKHR` will decrement it.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_NATIVE_WINDOW_IN_USE_KHR`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_metal\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_surface.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html), [VkMetalSurfaceCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMetalSurfaceCreateInfoEXT.html), [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html)
