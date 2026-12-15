[**VK_AMDX_multi_level_acceleration_structure**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMDX_multi_level_acceleration_structure.html) — device extension

## Description

This extension provides the ability to add up to 2 extra levels of instances to the acceleration structure hierarchy, giving applications more control over the granularity of large world updates, and enabling more possibilities for reduced memory footprints due to geometry reuse.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceMultiLevelAccelerationStructureFeaturesAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMultiLevelAccelerationStructureFeaturesAMDX.html)

## New Enum Constants

- `VK_AMDX_MULTI_LEVEL_ACCELERATION_STRUCTURE_EXTENSION_NAME`
- `VK_AMDX_MULTI_LEVEL_ACCELERATION_STRUCTURE_SPEC_VERSION`
- Extending [VkAccelerationStructureTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeKHR.html):

  - [VK\_ACCELERATION\_STRUCTURE\_TYPE\_MID\_LEVEL\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html)
- Extending [VkPipelineCreateFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2.html):

  - [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_ALLOW\_MULTI\_LEVEL\_ACCELERATION\_STRUCTURES\_BIT\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MULTI\_LEVEL\_ACCELERATION\_STRUCTURE\_FEATURES\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New Built-In Variables

- [`HitInstanceLevelAMDX`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-hitinstancelevel)

## New SPIR-V Capabilities

- [RayTracingMultiLevelAccelerationStructureAMDX](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-RayTracingMultiLevelAccelerationStructureAMDX)
- [RayQueryMultiLevelAccelerationStructureAMDX](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-RayQueryMultiLevelAccelerationStructureAMDX)

## Examples

None.
