[**VK_FUCHSIA_imagepipe_surface**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_imagepipe_surface.html) — instance extension

## Description

The `VK_FUCHSIA_imagepipe_surface` extension is an instance extension. It provides a mechanism to create a [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) object (defined by the `VK_KHR_surface` extension) that refers to a Fuchsia `imagePipeHandle`.

## New Commands

- [vkCreateImagePipeSurfaceFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateImagePipeSurfaceFUCHSIA.html)

## New Structures

- [VkImagePipeSurfaceCreateInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImagePipeSurfaceCreateInfoFUCHSIA.html)

## New Bitmasks

- [VkImagePipeSurfaceCreateFlagsFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImagePipeSurfaceCreateFlagsFUCHSIA.html)

## New Enum Constants

- `VK_FUCHSIA_IMAGEPIPE_SURFACE_EXTENSION_NAME`
- `VK_FUCHSIA_IMAGEPIPE_SURFACE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_IMAGEPIPE\_SURFACE\_CREATE\_INFO\_FUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
