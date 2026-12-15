[**vkCreateImagePipeSurfaceFUCHSIA**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateImagePipeSurfaceFUCHSIA.html) — Create a slink:VkSurfaceKHR object for a Fuchsia ImagePipe

To create a `VkSurfaceKHR` object for a Fuchsia ImagePipe, call:

```c
// Provided by VK_FUCHSIA_imagepipe_surface
VkResult vkCreateImagePipeSurfaceFUCHSIA(
    VkInstance instance,
    const VkImagePipeSurfaceCreateInfoFUCHSIA* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkSurfaceKHR* pSurface);
```

## Parameters

- `instance` is the instance to associate with the surface.
- `pCreateInfo` is a pointer to a [VkImagePipeSurfaceCreateInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImagePipeSurfaceCreateInfoFUCHSIA.html) structure containing parameters affecting the creation of the surface object.
- `pAllocator` is the allocator used for host memory allocated for the surface object when there is no more specific allocator available (see [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation)).
- `pSurface` is a pointer to a [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) handle in which the created surface object is returned.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_FUCHSIA\_imagepipe\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_imagepipe_surface.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkImagePipeSurfaceCreateInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImagePipeSurfaceCreateInfoFUCHSIA.html), [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html), [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html)
