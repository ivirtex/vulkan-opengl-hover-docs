[**VK_EXT_separate_stencil_usage**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_separate_stencil_usage.html) — device extension

## Description

This extension allows specifying separate usage flags for the stencil aspect of images with a depth-stencil format at image creation time.

## Promotion to Vulkan 1.2

All functionality in this extension is included in core Vulkan 1.2, with the EXT suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Structures

- Extending [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html):

  - [VkImageStencilUsageCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageStencilUsageCreateInfoEXT.html)

## New Enum Constants

- `VK_EXT_SEPARATE_STENCIL_USAGE_EXTENSION_NAME`
- `VK_EXT_SEPARATE_STENCIL_USAGE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_IMAGE\_STENCIL\_USAGE\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
