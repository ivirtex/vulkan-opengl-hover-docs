[**vkCreateSurfaceOHOS**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateSurfaceOHOS.html) — Create a slink:VkSurfaceKHR object for an Open Harmony OS native window

To create a `VkSurfaceKHR` object on Open Harmony OS platform, call:

```c
// Provided by VK_OHOS_surface
VkResult vkCreateSurfaceOHOS(
    VkInstance instance,
    const VkSurfaceCreateInfoOHOS* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkSurfaceKHR* pSurface);
```

## Parameters

- `instance` is the instance to associate the surface with.
- `pCreateInfo` is a pointer to a [VkSurfaceCreateInfoOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCreateInfoOHOS.html) structure containing parameters affecting the creation of the surface object.
- `pAllocator` is the allocator used for host memory allocated for the surface object when there is no more specific allocator available (see [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation)).
- `pSurface` is a pointer to a [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) handle in which the created surface object is returned.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_SURFACE_LOST_KHR`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_OHOS\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_OHOS_surface.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html), [VkSurfaceCreateInfoOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCreateInfoOHOS.html), [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html)
