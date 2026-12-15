[**VK_GGP_stream_descriptor_surface**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_GGP_stream_descriptor_surface.html) — instance extension

## Description

The `VK_GGP_stream_descriptor_surface` extension is an instance extension. It provides a mechanism to create a [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) object (defined by the `VK_KHR_surface` extension) that refers to a Google Games Platform `GgpStreamDescriptor`.

## New Commands

- [vkCreateStreamDescriptorSurfaceGGP](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateStreamDescriptorSurfaceGGP.html)

## New Structures

- [VkStreamDescriptorSurfaceCreateInfoGGP](https://docs.vulkan.org/refpages/latest/refpages/source/VkStreamDescriptorSurfaceCreateInfoGGP.html)

## New Bitmasks

- [VkStreamDescriptorSurfaceCreateFlagsGGP](https://docs.vulkan.org/refpages/latest/refpages/source/VkStreamDescriptorSurfaceCreateFlagsGGP.html)

## New Enum Constants

- `VK_GGP_STREAM_DESCRIPTOR_SURFACE_EXTENSION_NAME`
- `VK_GGP_STREAM_DESCRIPTOR_SURFACE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_STREAM\_DESCRIPTOR\_SURFACE\_CREATE\_INFO\_GGP](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
