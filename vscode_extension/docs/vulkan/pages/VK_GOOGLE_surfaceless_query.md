[**VK_GOOGLE_surfaceless_query**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_GOOGLE_surfaceless_query.html) — instance extension

## Description

This extension allows the [vkGetPhysicalDeviceSurfaceFormatsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceFormatsKHR.html) and [vkGetPhysicalDeviceSurfacePresentModesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfacePresentModesKHR.html) functions to accept [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) as their `surface` parameter, allowing potential surface formats, color spaces and present modes to be queried without providing a surface. Identically, [vkGetPhysicalDeviceSurfaceFormats2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceFormats2KHR.html), [vkGetPhysicalDeviceSurfacePresentModes2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfacePresentModes2EXT.html), and [vkGetPhysicalDeviceSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceCapabilities2KHR.html) would accept [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) in [VkPhysicalDeviceSurfaceInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSurfaceInfo2KHR.html)::`surface`. **This can only be supported on platforms where the results of these queries are surface-agnostic and a single presentation engine is the implicit target of all present operations**.

## New Enum Constants

- `VK_GOOGLE_SURFACELESS_QUERY_EXTENSION_NAME`
- `VK_GOOGLE_SURFACELESS_QUERY_SPEC_VERSION`
