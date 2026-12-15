[**VK_EXT_pipeline_creation_cache_control**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_pipeline_creation_cache_control.html) — device extension

## Description

This extension adds flags to `Vk*PipelineCreateInfo` and [VkPipelineCacheCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheCreateInfo.html) structures with the aim of improving the predictability of pipeline creation cost. The goal is to provide information about potentially expensive hazards within the client driver during pipeline creation to the application before carrying them out rather than after.

## Background

Pipeline creation is a costly operation, and the explicit nature of the Vulkan design means that cost is not hidden from the developer. Applications are also expected to schedule, prioritize, and load balance all calls for pipeline creation. It is strongly advised that applications create pipelines sufficiently ahead of their usage. Failure to do so will result in an unresponsive application, intermittent stuttering, or other poor user experiences. Proper usage of pipeline caches and/or derivative pipelines help mitigate this but is not assured to eliminate disruption in all cases. In the event that an ahead-of-time creation is not possible, considerations should be taken to ensure that the current execution context is suitable for the workload of pipeline creation including possible shader compilation.

Applications making API calls to create a pipeline must be prepared for any of the following to occur:

- OS/kernel calls to be made by the ICD
- Internal memory allocation not tracked by the `pAllocator` passed to `vkCreate*Pipelines`
- Internal thread synchronization or yielding of the current thread’s core
- Extremely long (multi-millisecond+), blocking, compilation times
- Arbitrary call stacks depths and stack memory usage

The job or task based game engines that are being developed to take advantage of explicit graphics APIs like Vulkan may behave exceptionally poorly if any of the above scenarios occur. However, most game engines are already built to “stream” in assets dynamically as the user plays the game. By adding control by way of [VkPipelineCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlags.html), we can require an ICD to report back a failure in critical execution paths rather than forcing an unexpected wait.

Applications can prevent unexpected compilation by setting [VK\_PIPELINE\_CREATE\_FAIL\_ON\_PIPELINE\_COMPILE\_REQUIRED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) on `Vk*PipelineCreateInfo`::`flags`. When set, an ICD must not attempt pipeline or shader compilation to create the pipeline object. In such a case, if the implementation fails to create a pipeline without compilation, the implementation **must** return the result [VK\_PIPELINE\_COMPILE\_REQUIRED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) and return [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) for the pipeline.

By default `vkCreate*Pipelines` calls must attempt to create all pipelines before returning. Setting [VK\_PIPELINE\_CREATE\_EARLY\_RETURN\_ON\_FAILURE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) on `Vk*PipelineCreateInfo`::`flags` can be used as an escape hatch for batched pipeline creates.

Hidden locks also add to the unpredictability of the cost of pipeline creation. The most common case of locks inside the `vkCreate*Pipelines` is internal synchronization of the [VkPipelineCache](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCache.html) object. [VK\_PIPELINE\_CACHE\_CREATE\_EXTERNALLY\_SYNCHRONIZED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheCreateFlagBits.html) can be set when calling [vkCreatePipelineCache](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreatePipelineCache.html) to state the cache is [externally synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-threadingbehavior).

The hope is that armed with this information application and engine developers can leverage existing asset streaming systems to recover from "just-in-time" pipeline creation stalls.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevicePipelineCreationCacheControlFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePipelineCreationCacheControlFeaturesEXT.html)

## New Enums

- [VkPipelineCacheCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheCreateFlagBits.html)

## New Enum Constants

- `VK_EXT_PIPELINE_CREATION_CACHE_CONTROL_EXTENSION_NAME`
- `VK_EXT_PIPELINE_CREATION_CACHE_CONTROL_SPEC_VERSION`
- Extending [VkPipelineCacheCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheCreateFlagBits.html):

  - [VK\_PIPELINE\_CACHE\_CREATE\_EXTERNALLY\_SYNCHRONIZED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheCreateFlagBits.html)
- Extending [VkPipelineCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html):

  - [VK\_PIPELINE\_CREATE\_EARLY\_RETURN\_ON\_FAILURE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
  - [VK\_PIPELINE\_CREATE\_FAIL\_ON\_PIPELINE\_COMPILE\_REQUIRED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
- Extending [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html):

  - [VK\_ERROR\_PIPELINE\_COMPILE\_REQUIRED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
  - [VK\_PIPELINE\_COMPILE\_REQUIRED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PIPELINE\_CREATION\_CACHE\_CONTROL\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Promotion to Vulkan 1.3

Vulkan APIs in this extension are included in core Vulkan 1.3, with the EXT suffix omitted. External interactions defined by this extension, such as SPIR-V token names, retain their original names. The original Vulkan API names are still available as aliases of the core functionality.
