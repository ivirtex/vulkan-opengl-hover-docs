[**VK_SEC_ubm_surface**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SEC_ubm_surface.html) — instance extension

## Description

The `VK_SEC_ubm_surface` extension is an instance extension. It provides a mechanism to create a [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) object (defined by the `VK_KHR_surface` extension) that refers to a UBM `ubm_surface`, as well as a query to determine support for rendering to a UBM compositor.

## New Commands

- [vkCreateUbmSurfaceSEC](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateUbmSurfaceSEC.html)
- [vkGetPhysicalDeviceUbmPresentationSupportSEC](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceUbmPresentationSupportSEC.html)

## New Structures

- [VkUbmSurfaceCreateInfoSEC](https://docs.vulkan.org/refpages/latest/refpages/source/VkUbmSurfaceCreateInfoSEC.html)

## New Bitmasks

- [VkUbmSurfaceCreateFlagsSEC](https://docs.vulkan.org/refpages/latest/refpages/source/VkUbmSurfaceCreateFlagsSEC.html)

## New Enum Constants

- `VK_SEC_UBM_SURFACE_EXTENSION_NAME`
- `VK_SEC_UBM_SURFACE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_UBM\_SURFACE\_CREATE\_INFO\_SEC](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
