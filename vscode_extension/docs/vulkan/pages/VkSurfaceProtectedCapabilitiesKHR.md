[**VkSurfaceProtectedCapabilitiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceProtectedCapabilitiesKHR.html) — Structure describing capability of a surface to be protected

An application queries if a protected [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) is displayable on a specific windowing system using `VkSurfaceProtectedCapabilitiesKHR`, which **can** be passed in `pNext` parameter of `VkSurfaceCapabilities2KHR`.

The `VkSurfaceProtectedCapabilitiesKHR` structure is defined as:

```c
// Provided by VK_KHR_surface_protected_capabilities
typedef struct VkSurfaceProtectedCapabilitiesKHR {
    VkStructureType sType;
    void* pNext;
    VkBool32 supportsProtected;
} VkSurfaceProtectedCapabilitiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `supportsProtected` specifies whether a protected swapchain created from [VkPhysicalDeviceSurfaceInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSurfaceInfo2KHR.html)::`surface` for a particular windowing system **can** be displayed on screen or not. If `supportsProtected` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then creation of swapchains with the [VK\_SWAPCHAIN\_CREATE\_PROTECTED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html) flag set **must** be supported for `surface`.

## Description

If the `VK_GOOGLE_surfaceless_query` extension is enabled, the value returned in `supportsProtected` will be identical for every valid surface created on this physical device, and so in the [vkGetPhysicalDeviceSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceCapabilities2KHR.html) call, [VkPhysicalDeviceSurfaceInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSurfaceInfo2KHR.html)::`surface` **can** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html). In that case, the contents of [VkSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2KHR.html)::`surfaceCapabilities` as well as any other structure chained to it will be [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).

## See Also

[VK\_KHR\_surface\_protected\_capabilities](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_surface_protected_capabilities.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
