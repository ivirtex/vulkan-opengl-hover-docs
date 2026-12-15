[**VK_NN_vi_surface**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NN_vi_surface.html) — instance extension

## Description

The `VK_NN_vi_surface` extension is an instance extension. It provides a mechanism to create a [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) object (defined by the `VK_KHR_surface` extension) associated with an `nn`::`vi`::`Layer`.

## New Commands

- [vkCreateViSurfaceNN](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateViSurfaceNN.html)

## New Structures

- [VkViSurfaceCreateInfoNN](https://docs.vulkan.org/refpages/latest/refpages/source/VkViSurfaceCreateInfoNN.html)

## New Bitmasks

- [VkViSurfaceCreateFlagsNN](https://docs.vulkan.org/refpages/latest/refpages/source/VkViSurfaceCreateFlagsNN.html)

## New Enum Constants

- `VK_NN_VI_SURFACE_EXTENSION_NAME`
- `VK_NN_VI_SURFACE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_VI\_SURFACE\_CREATE\_INFO\_NN](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
