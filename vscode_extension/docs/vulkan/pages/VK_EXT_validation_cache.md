[**VK_EXT_validation_cache**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_validation_cache.html) — device extension

## Description

This extension provides a mechanism for caching the results of potentially expensive internal validation operations across multiple runs of a Vulkan application. At the core is the [VkValidationCacheEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCacheEXT.html) object type, which is managed similarly to the existing [VkPipelineCache](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCache.html).

The new structure [VkShaderModuleValidationCacheCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleValidationCacheCreateInfoEXT.html) can be included in the `pNext` chain at [vkCreateShaderModule](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateShaderModule.html) time. It contains a [VkValidationCacheEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCacheEXT.html) to use when validating the [VkShaderModule](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModule.html).

## New Object Types

- [VkValidationCacheEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCacheEXT.html)

## New Commands

- [vkCreateValidationCacheEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateValidationCacheEXT.html)
- [vkDestroyValidationCacheEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyValidationCacheEXT.html)
- [vkGetValidationCacheDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetValidationCacheDataEXT.html)
- [vkMergeValidationCachesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkMergeValidationCachesEXT.html)

## New Structures

- [VkValidationCacheCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCacheCreateInfoEXT.html)
- Extending [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html), [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html):

  - [VkShaderModuleValidationCacheCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleValidationCacheCreateInfoEXT.html)

## New Enums

- [VkValidationCacheHeaderVersionEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCacheHeaderVersionEXT.html)

## New Bitmasks

- [VkValidationCacheCreateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCacheCreateFlagsEXT.html)

## New Enum Constants

- `VK_EXT_VALIDATION_CACHE_EXTENSION_NAME`
- `VK_EXT_VALIDATION_CACHE_SPEC_VERSION`
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_VALIDATION\_CACHE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_SHADER\_MODULE\_VALIDATION\_CACHE\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VALIDATION\_CACHE\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
