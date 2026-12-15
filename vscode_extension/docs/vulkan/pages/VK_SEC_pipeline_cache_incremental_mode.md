[**VK_SEC_pipeline_cache_incremental_mode**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SEC_pipeline_cache_incremental_mode.html) — device extension

## Description

This extension allows layered implementations such as ANGLE to modify the default behavior of VkPipelineCache to return only the incremental data from the previous call to vkGetPipelineCacheData. Application developers should avoid using this extension.

> There is currently no specification language written for this extension. The links to APIs defined by the extension are to stubs that only include generated content such as API declarations and implicit valid usage statements.

> This extension is only intended for use in specific embedded environments with known implementation details, and is therefore undocumented.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevicePipelineCacheIncrementalModeFeaturesSEC](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePipelineCacheIncrementalModeFeaturesSEC.html)

## New Enum Constants

- `VK_SEC_PIPELINE_CACHE_INCREMENTAL_MODE_EXTENSION_NAME`
- `VK_SEC_PIPELINE_CACHE_INCREMENTAL_MODE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PIPELINE\_CACHE\_INCREMENTAL\_MODE\_FEATURES\_SEC](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
