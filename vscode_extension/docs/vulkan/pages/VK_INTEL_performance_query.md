[**VK_INTEL_performance_query**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_INTEL_performance_query.html) — device extension

## Description

This extension allows an application to capture performance data to be interpreted by an external application or library.

Such a library is available at : [https://github.com/intel/metrics-discovery](https://github.com/intel/metrics-discovery)

Performance analysis tools such as [Graphics Performance Analyzers](https://www.intel.com/content/www/us/en/developer/tools/graphics-performance-analyzers/overview.html) make use of this extension and the metrics-discovery library to present the data in a human readable way.

## New Object Types

- [VkPerformanceConfigurationINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceConfigurationINTEL.html)

## New Commands

- [vkAcquirePerformanceConfigurationINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquirePerformanceConfigurationINTEL.html)
- [vkCmdSetPerformanceMarkerINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetPerformanceMarkerINTEL.html)
- [vkCmdSetPerformanceOverrideINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetPerformanceOverrideINTEL.html)
- [vkCmdSetPerformanceStreamMarkerINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetPerformanceStreamMarkerINTEL.html)
- [vkGetPerformanceParameterINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPerformanceParameterINTEL.html)
- [vkInitializePerformanceApiINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/vkInitializePerformanceApiINTEL.html)
- [vkQueueSetPerformanceConfigurationINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueSetPerformanceConfigurationINTEL.html)
- [vkReleasePerformanceConfigurationINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/vkReleasePerformanceConfigurationINTEL.html)
- [vkUninitializePerformanceApiINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/vkUninitializePerformanceApiINTEL.html)

## New Structures

- [VkInitializePerformanceApiInfoINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkInitializePerformanceApiInfoINTEL.html)
- [VkPerformanceConfigurationAcquireInfoINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceConfigurationAcquireInfoINTEL.html)
- [VkPerformanceMarkerInfoINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceMarkerInfoINTEL.html)
- [VkPerformanceOverrideInfoINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceOverrideInfoINTEL.html)
- [VkPerformanceStreamMarkerInfoINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceStreamMarkerInfoINTEL.html)
- [VkPerformanceValueINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueINTEL.html)
- Extending [VkQueryPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfo.html):

  - [VkQueryPoolCreateInfoINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfoINTEL.html)
  - [VkQueryPoolPerformanceQueryCreateInfoINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolPerformanceQueryCreateInfoINTEL.html)

## New Unions

- [VkPerformanceValueDataINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueDataINTEL.html)

## New Enums

- [VkPerformanceConfigurationTypeINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceConfigurationTypeINTEL.html)
- [VkPerformanceOverrideTypeINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceOverrideTypeINTEL.html)
- [VkPerformanceParameterTypeINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceParameterTypeINTEL.html)
- [VkPerformanceValueTypeINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueTypeINTEL.html)
- [VkQueryPoolSamplingModeINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolSamplingModeINTEL.html)

## New Enum Constants

- `VK_INTEL_PERFORMANCE_QUERY_EXTENSION_NAME`
- `VK_INTEL_PERFORMANCE_QUERY_SPEC_VERSION`
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_PERFORMANCE\_CONFIGURATION\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkQueryType](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html):

  - [VK\_QUERY\_TYPE\_PERFORMANCE\_QUERY\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_INITIALIZE\_PERFORMANCE\_API\_INFO\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PERFORMANCE\_CONFIGURATION\_ACQUIRE\_INFO\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PERFORMANCE\_MARKER\_INFO\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PERFORMANCE\_OVERRIDE\_INFO\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PERFORMANCE\_STREAM\_MARKER\_INFO\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_QUERY\_POOL\_CREATE\_INFO\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_QUERY\_POOL\_PERFORMANCE\_QUERY\_CREATE\_INFO\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Example Code

```c
// A previously created device
VkDevice device;

// A queue derived from the device
VkQueue queue;

VkInitializePerformanceApiInfoINTEL performanceApiInfoIntel = {
  VK_STRUCTURE_TYPE_INITIALIZE_PERFORMANCE_API_INFO_INTEL,
  NULL,
  NULL
};

vkInitializePerformanceApiINTEL(
  device,
  &performanceApiInfoIntel);

VkQueryPoolPerformanceQueryCreateInfoINTEL queryPoolIntel = {
  VK_STRUCTURE_TYPE_QUERY_POOL_CREATE_INFO_INTEL,
  NULL,
  VK_QUERY_POOL_SAMPLING_MODE_MANUAL_INTEL,
};

VkQueryPoolCreateInfo queryPoolCreateInfo = {
  VK_STRUCTURE_TYPE_QUERY_POOL_CREATE_INFO,
  &queryPoolIntel,
  0,
  VK_QUERY_TYPE_PERFORMANCE_QUERY_INTEL,
  1,
  0
};

VkQueryPool queryPool;

VkResult result = vkCreateQueryPool(
  device,
  &queryPoolCreateInfo,
  NULL,
  &queryPool);

assert(VK_SUCCESS == result);

// A command buffer we want to record counters on
VkCommandBuffer commandBuffer;

VkCommandBufferBeginInfo commandBufferBeginInfo = {
  VK_STRUCTURE_TYPE_COMMAND_BUFFER_BEGIN_INFO,
  NULL,
  VK_COMMAND_BUFFER_USAGE_ONE_TIME_SUBMIT_BIT,
  NULL
};

result = vkBeginCommandBuffer(commandBuffer, &commandBufferBeginInfo);

assert(VK_SUCCESS == result);

vkCmdResetQueryPool(
  commandBuffer,
  queryPool,
  0,
  1);

vkCmdBeginQuery(
  commandBuffer,
  queryPool,
  0,
  0);

// Perform the commands you want to get performance information on
// ...

// Perform a barrier to ensure all previous commands were complete before
// ending the query
vkCmdPipelineBarrier(commandBuffer,
  VK_PIPELINE_STAGE_BOTTOM_OF_PIPE_BIT,
  VK_PIPELINE_STAGE_BOTTOM_OF_PIPE_BIT,
  0,
  0,
  NULL,
  0,
  NULL,
  0,
  NULL);

vkCmdEndQuery(
  commandBuffer,
  queryPool,
  0);

result = vkEndCommandBuffer(commandBuffer);

assert(VK_SUCCESS == result);

VkPerformanceConfigurationAcquireInfoINTEL performanceConfigurationAcquireInfo = {
  VK_STRUCTURE_TYPE_PERFORMANCE_CONFIGURATION_ACQUIRE_INFO_INTEL,
  NULL,
  VK_PERFORMANCE_CONFIGURATION_TYPE_COMMAND_QUEUE_METRICS_DISCOVERY_ACTIVATED_INTEL
};

VkPerformanceConfigurationINTEL performanceConfigurationIntel;

result = vkAcquirePerformanceConfigurationINTEL(
  device,
  &performanceConfigurationAcquireInfo,
  &performanceConfigurationIntel);

vkQueueSetPerformanceConfigurationINTEL(queue, performanceConfigurationIntel);

assert(VK_SUCCESS == result);

// Submit the command buffer and wait for its completion
// ...

result = vkReleasePerformanceConfigurationINTEL(
  device,
  performanceConfigurationIntel);

assert(VK_SUCCESS == result);

// Get the report size from metrics-discovery's QueryReportSize

result = vkGetQueryPoolResults(
  device,
  queryPool,
  0, 1, QueryReportSize,
  data, QueryReportSize, 0);

assert(VK_SUCCESS == result);

// The data can then be passed back to metrics-discovery from which
// human readable values can be queried.
```
