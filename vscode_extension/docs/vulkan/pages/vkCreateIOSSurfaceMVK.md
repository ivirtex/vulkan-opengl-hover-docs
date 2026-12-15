[**vkCreateIOSSurfaceMVK**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateIOSSurfaceMVK.html) — Create a VkSurfaceKHR object for an iOS UIView

To create a `VkSurfaceKHR` object for an iOS `UIView` or [CAMetalLayer](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html), call:

```c
// Provided by VK_MVK_ios_surface
VkResult vkCreateIOSSurfaceMVK(
    VkInstance instance,
    const VkIOSSurfaceCreateInfoMVK* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkSurfaceKHR* pSurface);
```

## Parameters

- `instance` is the instance with which to associate the surface.
- `pCreateInfo` is a pointer to a [VkIOSSurfaceCreateInfoMVK](https://docs.vulkan.org/refpages/latest/refpages/source/VkIOSSurfaceCreateInfoMVK.html) structure containing parameters affecting the creation of the surface object.
- `pAllocator` is the allocator used for host memory allocated for the surface object when there is no more specific allocator available (see [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation)).
- `pSurface` is a pointer to a [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) handle in which the created surface object is returned.

## Description

> The `vkCreateIOSSurfaceMVK` function is considered legacy and has been superseded by [vkCreateMetalSurfaceEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateMetalSurfaceEXT.html) from the `VK_EXT_metal_surface` extension.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_NATIVE_WINDOW_IN_USE_KHR`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_MVK\_ios\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MVK_ios_surface.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkIOSSurfaceCreateInfoMVK](https://docs.vulkan.org/refpages/latest/refpages/source/VkIOSSurfaceCreateInfoMVK.html), [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html), [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html)
