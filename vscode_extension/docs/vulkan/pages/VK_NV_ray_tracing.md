[**VK_NV_ray_tracing**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html) — device extension

## Description

Rasterization has been the dominant method to produce interactive graphics, but increasing performance of graphics hardware has made ray tracing a viable option for interactive rendering. Being able to integrate ray tracing with traditional rasterization makes it easier for applications to incrementally add ray traced effects to existing applications or to do hybrid approaches with rasterization for primary visibility and ray tracing for secondary queries.

To enable ray tracing, this extension adds a few different categories of new functionality:

- Acceleration structure objects and build commands
- A new pipeline type with new shader domains
- An indirection table to link shader groups with acceleration structure items

This extension adds support for the following SPIR-V extension in Vulkan:

- `SPV_NV_ray_tracing`

## New Object Types

- [VkAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureNV.html)

## New Commands

- [vkBindAccelerationStructureMemoryNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindAccelerationStructureMemoryNV.html)
- [vkCmdBuildAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildAccelerationStructureNV.html)
- [vkCmdCopyAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyAccelerationStructureNV.html)
- [vkCmdTraceRaysNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysNV.html)
- [vkCmdWriteAccelerationStructuresPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesNV.html)
- [vkCompileDeferredNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCompileDeferredNV.html)
- [vkCreateAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateAccelerationStructureNV.html)
- [vkCreateRayTracingPipelinesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateRayTracingPipelinesNV.html)
- [vkDestroyAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyAccelerationStructureNV.html)
- [vkGetAccelerationStructureHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetAccelerationStructureHandleNV.html)
- [vkGetAccelerationStructureMemoryRequirementsNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetAccelerationStructureMemoryRequirementsNV.html)
- [vkGetRayTracingShaderGroupHandlesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetRayTracingShaderGroupHandlesNV.html)

## New Structures

- [VkAabbPositionsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAabbPositionsNV.html)
- [VkAccelerationStructureCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfoNV.html)
- [VkAccelerationStructureInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureInfoNV.html)
- [VkAccelerationStructureInstanceNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureInstanceNV.html)
- [VkAccelerationStructureMemoryRequirementsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMemoryRequirementsInfoNV.html)
- [VkBindAccelerationStructureMemoryInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindAccelerationStructureMemoryInfoNV.html)
- [VkGeometryAABBNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryAABBNV.html)
- [VkGeometryDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryDataNV.html)
- [VkGeometryNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryNV.html)
- [VkGeometryTrianglesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTrianglesNV.html)
- [VkRayTracingPipelineCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoNV.html)
- [VkRayTracingShaderGroupCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupCreateInfoNV.html)
- [VkTransformMatrixNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkTransformMatrixNV.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceRayTracingPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRayTracingPropertiesNV.html)
- Extending [VkWriteDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html):

  - [VkWriteDescriptorSetAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSetAccelerationStructureNV.html)

If [VK\_KHR\_get\_memory\_requirements2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_memory_requirements2.html) or [Vulkan Version 1.1](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.1) is supported:

- [VkMemoryRequirements2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements2KHR.html)

## New Enums

- [VkAccelerationStructureMemoryRequirementsTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMemoryRequirementsTypeNV.html)
- [VkAccelerationStructureTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html)
- [VkBuildAccelerationStructureFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html)
- [VkCopyAccelerationStructureModeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html)
- [VkGeometryFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagBitsNV.html)
- [VkGeometryInstanceFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html)
- [VkGeometryTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html)
- [VkRayTracingShaderGroupTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html)

## New Bitmasks

- [VkBuildAccelerationStructureFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagsNV.html)
- [VkGeometryFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagsNV.html)
- [VkGeometryInstanceFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagsNV.html)

## New Enum Constants

- `VK_NV_RAY_TRACING_EXTENSION_NAME`
- `VK_NV_RAY_TRACING_SPEC_VERSION`
- [VK\_SHADER\_UNUSED\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_UNUSED_NV.html)
- Extending [VkAccelerationStructureTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeKHR.html):

  - [VK\_ACCELERATION\_STRUCTURE\_TYPE\_BOTTOM\_LEVEL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html)
  - [VK\_ACCELERATION\_STRUCTURE\_TYPE\_TOP\_LEVEL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html)
- Extending [VkAccessFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html):

  - [VK\_ACCESS\_ACCELERATION\_STRUCTURE\_READ\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html)
  - [VK\_ACCESS\_ACCELERATION\_STRUCTURE\_WRITE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html)
- Extending [VkBufferUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html):

  - [VK\_BUFFER\_USAGE\_RAY\_TRACING\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html)
- Extending [VkBuildAccelerationStructureFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsKHR.html):

  - [VK\_BUILD\_ACCELERATION\_STRUCTURE\_ALLOW\_COMPACTION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html)
  - [VK\_BUILD\_ACCELERATION\_STRUCTURE\_ALLOW\_UPDATE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html)
  - [VK\_BUILD\_ACCELERATION\_STRUCTURE\_LOW\_MEMORY\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html)
  - [VK\_BUILD\_ACCELERATION\_STRUCTURE\_PREFER\_FAST\_BUILD\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html)
  - [VK\_BUILD\_ACCELERATION\_STRUCTURE\_PREFER\_FAST\_TRACE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html)
- Extending [VkCopyAccelerationStructureModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeKHR.html):

  - [VK\_COPY\_ACCELERATION\_STRUCTURE\_MODE\_CLONE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html)
  - [VK\_COPY\_ACCELERATION\_STRUCTURE\_MODE\_COMPACT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html)
- Extending [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html):

  - [VK\_DESCRIPTOR\_TYPE\_ACCELERATION\_STRUCTURE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
- Extending [VkGeometryFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagBitsKHR.html):

  - [VK\_GEOMETRY\_NO\_DUPLICATE\_ANY\_HIT\_INVOCATION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagBitsNV.html)
  - [VK\_GEOMETRY\_OPAQUE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagBitsNV.html)
- Extending [VkGeometryInstanceFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsKHR.html):

  - [VK\_GEOMETRY\_INSTANCE\_FORCE\_NO\_OPAQUE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html)
  - [VK\_GEOMETRY\_INSTANCE\_FORCE\_OPAQUE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html)
  - [VK\_GEOMETRY\_INSTANCE\_TRIANGLE\_CULL\_DISABLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html)
  - [VK\_GEOMETRY\_INSTANCE\_TRIANGLE\_FRONT\_COUNTERCLOCKWISE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html)
- Extending [VkGeometryTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeKHR.html):

  - [VK\_GEOMETRY\_TYPE\_AABBS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html)
  - [VK\_GEOMETRY\_TYPE\_TRIANGLES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html)
- Extending [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html):

  - [VK\_INDEX\_TYPE\_NONE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html)
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_ACCELERATION\_STRUCTURE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkPipelineBindPoint](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html):

  - [VK\_PIPELINE\_BIND\_POINT\_RAY\_TRACING\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html)
- Extending [VkPipelineCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html):

  - [VK\_PIPELINE\_CREATE\_DEFER\_COMPILE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
- Extending [VkPipelineStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html):

  - [VK\_PIPELINE\_STAGE\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_RAY\_TRACING\_SHADER\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
- Extending [VkQueryType](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html):

  - [VK\_QUERY\_TYPE\_ACCELERATION\_STRUCTURE\_COMPACTED\_SIZE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html)
- Extending [VkRayTracingShaderGroupTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeKHR.html):

  - [VK\_RAY\_TRACING\_SHADER\_GROUP\_TYPE\_GENERAL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html)
  - [VK\_RAY\_TRACING\_SHADER\_GROUP\_TYPE\_PROCEDURAL\_HIT\_GROUP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html)
  - [VK\_RAY\_TRACING\_SHADER\_GROUP\_TYPE\_TRIANGLES\_HIT\_GROUP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html)
- Extending [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html):

  - [VK\_SHADER\_STAGE\_ANY\_HIT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html)
  - [VK\_SHADER\_STAGE\_CALLABLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html)
  - [VK\_SHADER\_STAGE\_CLOSEST\_HIT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html)
  - [VK\_SHADER\_STAGE\_INTERSECTION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html)
  - [VK\_SHADER\_STAGE\_MISS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html)
  - [VK\_SHADER\_STAGE\_RAYGEN\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ACCELERATION\_STRUCTURE\_CREATE\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_ACCELERATION\_STRUCTURE\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_ACCELERATION\_STRUCTURE\_MEMORY\_REQUIREMENTS\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BIND\_ACCELERATION\_STRUCTURE\_MEMORY\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_GEOMETRY\_AABB\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_GEOMETRY\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_GEOMETRY\_TRIANGLES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_RAY\_TRACING\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RAY\_TRACING\_PIPELINE\_CREATE\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RAY\_TRACING\_SHADER\_GROUP\_CREATE\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_WRITE\_DESCRIPTOR\_SET\_ACCELERATION\_STRUCTURE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_EXT\_debug\_report](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_report.html) is supported:

- Extending [VkDebugReportObjectTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html):

  - [VK\_DEBUG\_REPORT\_OBJECT\_TYPE\_ACCELERATION\_STRUCTURE\_NV\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html)

## New or Modified Built-In Variables

- [`LaunchIdNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-launchid)
- [`LaunchSizeNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-launchsize)
- [`WorldRayOriginNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-worldrayorigin)
- [`WorldRayDirectionNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-worldraydirection)
- [`ObjectRayOriginNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-objectrayorigin)
- [`ObjectRayDirectionNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-objectraydirection)
- [`RayTminNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-raytmin)
- [`RayTmaxNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-raytmax)
- [`InstanceCustomIndexNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-instancecustomindex)
- [`InstanceId`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-instanceid)
- [`ObjectToWorldNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-objecttoworld)
- [`WorldToObjectNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-worldtoobject)
- [`HitTNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-hitt)
- [`HitKindNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-hitkind)
- [`IncomingRayFlagsNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-incomingrayflags)
- (modified)`PrimitiveId`

## New SPIR-V Capabilities

- [`RayTracingNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-RayTracingNV)

## Sample Code

Example ray generation GLSL shader

```c
#version 450 core
#extension GL_NV_ray_tracing : require
layout(set = 0, binding = 0, rgba8) uniform image2D image;
layout(set = 0, binding = 1) uniform accelerationStructureNV as;
layout(location = 0) rayPayloadNV float payload;

void main()
{
   vec4 col = vec4(0, 0, 0, 1);

   vec3 origin = vec3(float(gl_LaunchIDNV.x)/float(gl_LaunchSizeNV.x), float(gl_LaunchIDNV.y)/float(gl_LaunchSizeNV.y), 1.0);
   vec3 dir = vec3(0.0, 0.0, -1.0);

   traceNV(as, 0, 0xff, 0, 1, 0, origin, 0.0, dir, 1000.0, 0);

   col.y = payload;

   imageStore(image, ivec2(gl_LaunchIDNV.xy), col);
}
```
