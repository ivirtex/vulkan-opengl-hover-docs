[**VK_EXT_validation_features**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_validation_features.html) — instance extension

## Description

This extension provides the [VkValidationFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeaturesEXT.html) structure that can be included in the `pNext` chain of the [VkInstanceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateInfo.html) structure passed as the `pCreateInfo` parameter of [vkCreateInstance](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateInstance.html). The structure contains an array of [VkValidationFeatureEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureEnableEXT.html) enum values that enable specific validation features that are disabled by default. The structure also contains an array of [VkValidationFeatureDisableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureDisableEXT.html) enum values that disable specific validation layer features that are enabled by default.

## Deprecation by `VK_EXT_layer_settings`

Functionality in this extension is subsumed into the `VK_EXT_layer_settings` extension.

## New Structures

- Extending [VkInstanceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateInfo.html), [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html), [VkShaderCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateInfoEXT.html), [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html), [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), [VkComputePipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputePipelineCreateInfo.html), [VkRayTracingPipelineCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoKHR.html):

  - [VkValidationFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeaturesEXT.html)

## New Enums

- [VkValidationFeatureDisableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureDisableEXT.html)
- [VkValidationFeatureEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureEnableEXT.html)

## New Enum Constants

- `VK_EXT_VALIDATION_FEATURES_EXTENSION_NAME`
- `VK_EXT_VALIDATION_FEATURES_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_VALIDATION\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
