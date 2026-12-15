[**VkPhysicalDeviceSurfaceInfo2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSurfaceInfo2KHR.html) — Structure specifying a surface and related swapchain creation parameters

The `VkPhysicalDeviceSurfaceInfo2KHR` structure is defined as:

```c
// Provided by VK_KHR_get_surface_capabilities2
typedef struct VkPhysicalDeviceSurfaceInfo2KHR {
    VkStructureType sType;
    const void* pNext;
    VkSurfaceKHR surface;
} VkPhysicalDeviceSurfaceInfo2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `surface` is the surface that will be associated with the swapchain.

## Description

The members of `VkPhysicalDeviceSurfaceInfo2KHR` correspond to the arguments to [vkGetPhysicalDeviceSurfaceCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceCapabilitiesKHR.html), with `sType` and `pNext` added for extensibility.

Additional capabilities of a surface **may** be available to swapchains created with different full-screen exclusive settings - particularly if exclusive full-screen access is application controlled. These additional capabilities **can** be queried by adding a [VkSurfaceFullScreenExclusiveInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFullScreenExclusiveInfoEXT.html) structure to the `pNext` chain of this structure when used to query surface properties. Additionally, for Win32 surfaces with application controlled exclusive full-screen access, chaining a [VkSurfaceFullScreenExclusiveWin32InfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFullScreenExclusiveWin32InfoEXT.html) structure **may** also report additional surface capabilities. These additional capabilities only apply to swapchains created with the same parameters included in the `pNext` chain of [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html).

### Valid Usage

- If the `pNext` chain includes a [VkSurfaceFullScreenExclusiveInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFullScreenExclusiveInfoEXT.html) structure with its `fullScreenExclusive` member set to [VK\_FULL\_SCREEN\_EXCLUSIVE\_APPLICATION\_CONTROLLED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFullScreenExclusiveEXT.html), and `surface` was created using [vkCreateWin32SurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateWin32SurfaceKHR.html), a [VkSurfaceFullScreenExclusiveWin32InfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFullScreenExclusiveWin32InfoEXT.html) structure **must** be included in the `pNext` chain
- If surface is not VK\_NULL\_HANDLE, and the `VK_GOOGLE_surfaceless_query` extension is not enabled, `surface` **must** be a valid [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) handle

## See Also

[VK\_KHR\_get\_surface\_capabilities2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_surface_capabilities2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html), [vkGetDeviceGroupSurfacePresentModes2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceGroupSurfacePresentModes2EXT.html), [vkGetPhysicalDeviceSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceCapabilities2KHR.html), [vkGetPhysicalDeviceSurfaceFormats2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceFormats2KHR.html), [vkGetPhysicalDeviceSurfacePresentModes2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfacePresentModes2EXT.html)
