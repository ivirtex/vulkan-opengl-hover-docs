[**VK_EXT_pipeline_properties**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_pipeline_properties.html) — device extension

## Description

Vulkan SC requires offline compilation of pipelines. In order to support this, the pipeline state is represented in a [JSON schema](https://github.com/KhronosGroup/VulkanSC-Docs/wiki/JSON-schema) that is read by an offline tool for compilation.

One method of developing a Vulkan SC application is to author a Vulkan application and use a layer to record and serialize the pipeline state and shaders for offline compilation. Each pipeline is represented by a separate JSON file, and can be identified with a `pipelineIdentifier`.

Once the pipelines have been compiled by the offline pipeline cache compiler, the Vulkan SC application can then use this `pipelineIdentifier` for identifying the pipeline via Vulkan SC’s `VkPipelineIdentifierInfo` structure.

This extension allows the Vulkan application to query the `pipelineIdentifier` associated with each pipeline so that the application can store this with its pipeline metadata and the Vulkan SC application will then use to map the same state to an entry in the Vulkan SC pipeline cache.

It is expected that this extension will initially be implemented in the json generation layer, although we can envision that there might be future uses for it in native Vulkan drivers as well.

## New Commands

- [vkGetPipelinePropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelinePropertiesEXT.html)

## New Structures

- [VkPipelineInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineInfoEXT.html)
- [VkPipelinePropertiesIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelinePropertiesIdentifierEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevicePipelinePropertiesFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePipelinePropertiesFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_PIPELINE_PROPERTIES_EXTENSION_NAME`
- `VK_EXT_PIPELINE_PROPERTIES_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PIPELINE\_PROPERTIES\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_PROPERTIES\_IDENTIFIER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
