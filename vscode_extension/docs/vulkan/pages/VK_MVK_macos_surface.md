[**VK_MVK_macos_surface**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MVK_macos_surface.html) — instance extension

## Description

The `VK_MVK_macos_surface` extension is an instance extension. It provides a mechanism to create a [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) object (defined by the `VK_KHR_surface` extension) based on an `NSView`, the native surface type of macOS, which is underpinned by a [CAMetalLayer](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html), to support rendering to the surface using Apple’s Metal framework.

## Deprecation by `VK_EXT_metal_surface`

The `VK_MVK_macos_surface` extension is considered deprecated and has been superseded by the `VK_EXT_metal_surface` extension.

## New Commands

- [vkCreateMacOSSurfaceMVK](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateMacOSSurfaceMVK.html)

## New Structures

- [VkMacOSSurfaceCreateInfoMVK](https://docs.vulkan.org/refpages/latest/refpages/source/VkMacOSSurfaceCreateInfoMVK.html)

## New Bitmasks

- [VkMacOSSurfaceCreateFlagsMVK](https://docs.vulkan.org/refpages/latest/refpages/source/VkMacOSSurfaceCreateFlagsMVK.html)

## New Enum Constants

- `VK_MVK_MACOS_SURFACE_EXTENSION_NAME`
- `VK_MVK_MACOS_SURFACE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_MACOS\_SURFACE\_CREATE\_INFO\_MVK](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
