[**VK_MVK_ios_surface**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MVK_ios_surface.html) — instance extension

## Description

The `VK_MVK_ios_surface` extension is an instance extension. It provides a mechanism to create a [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) object (defined by the `VK_KHR_surface` extension) based on a `UIView`, the native surface type of iOS, which is underpinned by a [CAMetalLayer](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html), to support rendering to the surface using Apple’s Metal framework.

## Deprecation by `VK_EXT_metal_surface`

The `VK_MVK_ios_surface` extension is considered deprecated and has been superseded by the `VK_EXT_metal_surface` extension.

## New Commands

- [vkCreateIOSSurfaceMVK](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateIOSSurfaceMVK.html)

## New Structures

- [VkIOSSurfaceCreateInfoMVK](https://docs.vulkan.org/refpages/latest/refpages/source/VkIOSSurfaceCreateInfoMVK.html)

## New Bitmasks

- [VkIOSSurfaceCreateFlagsMVK](https://docs.vulkan.org/refpages/latest/refpages/source/VkIOSSurfaceCreateFlagsMVK.html)

## New Enum Constants

- `VK_MVK_IOS_SURFACE_EXTENSION_NAME`
- `VK_MVK_IOS_SURFACE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_IOS\_SURFACE\_CREATE\_INFO\_MVK](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
