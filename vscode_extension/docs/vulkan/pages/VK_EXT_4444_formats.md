[**VK_EXT_4444_formats**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_4444_formats.html) — device extension

## Description

This extension defines the [VK\_FORMAT\_A4R4G4B4\_UNORM\_PACK16\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) and [VK\_FORMAT\_A4B4G4R4\_UNORM\_PACK16\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) formats which are defined in other current graphics APIs.

This extension may be useful for building translation layers for those APIs or for porting applications that use these formats without having to resort to swizzles.

When VK\_EXT\_custom\_border\_color is used, these formats are not subject to the same restrictions for border color without format as with VK\_FORMAT\_B4G4R4A4\_UNORM\_PACK16.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevice4444FormatsFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice4444FormatsFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_4444_FORMATS_EXTENSION_NAME`
- `VK_EXT_4444_FORMATS_SPEC_VERSION`
- Extending [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html):

  - [VK\_FORMAT\_A4B4G4R4\_UNORM\_PACK16\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_A4R4G4B4\_UNORM\_PACK16\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_4444\_FORMATS\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Promotion to Vulkan 1.3

The format enumerants introduced by the extension are included in core Vulkan 1.3, with the EXT suffix omitted. However, runtime support for these formats is optional in core Vulkan 1.3, while if this extension is supported, runtime support is mandatory. The feature structure is not promoted. The original enum names are still available as aliases of the core functionality.
