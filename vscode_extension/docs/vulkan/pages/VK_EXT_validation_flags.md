[**VK_EXT_validation_flags**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_validation_flags.html) — instance extension

## Description

This extension provides the [VkValidationFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFlagsEXT.html) structure that can be included in the `pNext` chain of the [VkInstanceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateInfo.html) structure passed as the `pCreateInfo` parameter of [vkCreateInstance](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateInstance.html). The structure contains an array of [VkValidationCheckEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCheckEXT.html) values that will be disabled by the validation layers.

## Deprecation by `VK_EXT_layer_settings`

Functionality in this extension is subsumed into the `VK_EXT_layer_settings` extension.

## New Structures

- Extending [VkInstanceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateInfo.html):

  - [VkValidationFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFlagsEXT.html)

## New Enums

- [VkValidationCheckEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCheckEXT.html)

## New Enum Constants

- `VK_EXT_VALIDATION_FLAGS_EXTENSION_NAME`
- `VK_EXT_VALIDATION_FLAGS_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_VALIDATION\_FLAGS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
