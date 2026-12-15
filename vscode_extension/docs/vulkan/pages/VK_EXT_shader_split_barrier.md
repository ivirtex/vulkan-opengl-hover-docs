[**VK_EXT_shader_split_barrier**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_split_barrier.html) — device extension

## Description

This extension splits `OpControlBarrier` by exposing two new barrier operations with [`SPV_EXT_split_barrier`](https://github.khronos.org/SPIRV-Registry/extensions/EXT/SPV_EXT_split_barrier.html):

- `OpControlBarrierArriveEXT` - notifies that invocation has arrived here
- `OpControlBarrierWaitEXT` - waits on all invocations before proceeding execution

In the Vulkan context, this allows apps to synchronize Subgroup execution flow within a Workgroup without requiring all Subgroups to wait at the arrival condition before proceeding to execute independent work. It also permits synchronizing memory access like other control barriers.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceShaderSplitBarrierFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderSplitBarrierFeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceShaderSplitBarrierPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderSplitBarrierPropertiesEXT.html)

## New Enum Constants

- `VK_EXT_SHADER_SPLIT_BARRIER_EXTENSION_NAME`
- `VK_EXT_SHADER_SPLIT_BARRIER_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_SPLIT\_BARRIER\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_SPLIT\_BARRIER\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
