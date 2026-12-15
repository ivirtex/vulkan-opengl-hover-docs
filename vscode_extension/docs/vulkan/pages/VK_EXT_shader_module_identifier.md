[**VK_EXT_shader_module_identifier**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_module_identifier.html) — device extension

## Description

Some applications generate SPIR-V code at runtime. When pipeline caches are primed, either explicitly through e.g. [VkPipelineCache](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCache.html) mechanisms, or implicitly through driver managed caches, having to re-generate SPIR-V modules is redundant. SPIR-V modules could be cached on disk by an application, but the extra disk size requirement might be prohibitive in some use cases.

This extension adds the ability for an application to query a small identifier associated with a [VkShaderModule](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModule.html). On subsequent runs of the application, the same identifier **can** be provided in lieu of a [VkShaderModule](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModule.html) object. A pipeline creation call with such a module **may** succeed if a pipeline could be created without invoking compilation, and information inside the SPIR-V module is not required by the implementation.

[VK\_PIPELINE\_CREATE\_FAIL\_ON\_PIPELINE\_COMPILE\_REQUIRED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) **must** be used if only the identifier is provided, and this use case is intended to work like a non-blocking, speculative compile. Applications **can** fallback as necessary.

The main motivation for identifying the module itself and not the entire pipeline is that pipeline identifiers change when a driver is updated, but module identifiers are expected to be stable for any particular driver implementation. This approach is helpful for shader pre-compilation systems which can prime pipeline caches ahead of time. When on-disk pipeline caches are updated, the same shader identifiers could lead to a pipeline cache hit.

## New Commands

- [vkGetShaderModuleCreateInfoIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetShaderModuleCreateInfoIdentifierEXT.html)
- [vkGetShaderModuleIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetShaderModuleIdentifierEXT.html)

## New Structures

- [VkShaderModuleIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleIdentifierEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceShaderModuleIdentifierFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderModuleIdentifierFeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceShaderModuleIdentifierPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderModuleIdentifierPropertiesEXT.html)
- Extending [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html):

  - [VkPipelineShaderStageModuleIdentifierCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageModuleIdentifierCreateInfoEXT.html)

## New Enum Constants

- `VK_EXT_SHADER_MODULE_IDENTIFIER_EXTENSION_NAME`
- `VK_EXT_SHADER_MODULE_IDENTIFIER_SPEC_VERSION`
- [VK\_MAX\_SHADER\_MODULE\_IDENTIFIER\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_SHADER_MODULE_IDENTIFIER_SIZE_EXT.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_MODULE\_IDENTIFIER\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_MODULE\_IDENTIFIER\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_SHADER\_STAGE\_MODULE\_IDENTIFIER\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SHADER\_MODULE\_IDENTIFIER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
