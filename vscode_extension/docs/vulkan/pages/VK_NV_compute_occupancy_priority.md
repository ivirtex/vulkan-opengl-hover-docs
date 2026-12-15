[**VK_NV_compute_occupancy_priority**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_compute_occupancy_priority.html) — device extension

## Description

This extension provides applications with control over how their compute workloads utilize GPU compute resources, specifically allowing prioritization relative to other simultaneously executing workloads. Applications can specify the priority with which compute workloads should occupy GPU compute resources, allowing for a fine-grained distinction between workloads that may want to execute at a background priority over a long period of time versus workloads with harder latency requirements.

The extension introduces a new command [vkCmdSetComputeOccupancyPriorityNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetComputeOccupancyPriorityNV.html) that allows applications to set the occupancy priority for subsequent compute dispatches. The occupancy priority affects how compute workloads utilize GPU compute resources relative to other simultaneously executing workloads.

The occupancy priority is stateful on a command buffer. All commands listed in the [Dispatching Commands](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dispatch) chapter issued subsequent to a [vkCmdSetComputeOccupancyPriorityNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetComputeOccupancyPriorityNV.html) call will be executed with the specified priority parameters until another [vkCmdSetComputeOccupancyPriorityNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetComputeOccupancyPriorityNV.html) call is made.

For convenience, three named occupancy priority values are defined:

- **VK\_COMPUTE\_OCCUPANCY\_PRIORITY\_LOW\_NV** - a constant value that can be used for [VkComputeOccupancyPriorityParametersNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputeOccupancyPriorityParametersNV.html)::`occupancyPriority` to specify a low priority level.
- **VK\_COMPUTE\_OCCUPANCY\_PRIORITY\_NORMAL\_NV** - a constant value that can be used for [VkComputeOccupancyPriorityParametersNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputeOccupancyPriorityParametersNV.html)::`occupancyPriority` to specify a normal priority level. This represents the default priority level.
- **VK\_COMPUTE\_OCCUPANCY\_PRIORITY\_HIGH\_NV** - a constant value that can be used for [VkComputeOccupancyPriorityParametersNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputeOccupancyPriorityParametersNV.html)::`occupancyPriority` to specify a high priority level.

All command buffers (primary and secondary) start with a priority level equal to the VK\_COMPUTE\_OCCUPANCY\_PRIORITY\_NORMAL\_NV value. The priority state is not inherited by secondary command buffers - each command buffer maintains its own independent priority state.

## New Commands

- [vkCmdSetComputeOccupancyPriorityNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetComputeOccupancyPriorityNV.html)

## New Structures

- [VkComputeOccupancyPriorityParametersNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputeOccupancyPriorityParametersNV.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceComputeOccupancyPriorityFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceComputeOccupancyPriorityFeaturesNV.html)

## New Enum Constants

- [VK\_COMPUTE\_OCCUPANCY\_PRIORITY\_HIGH\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VK_COMPUTE_OCCUPANCY_PRIORITY_HIGH_NV.html)
- [VK\_COMPUTE\_OCCUPANCY\_PRIORITY\_LOW\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VK_COMPUTE_OCCUPANCY_PRIORITY_LOW_NV.html)
- [VK\_COMPUTE\_OCCUPANCY\_PRIORITY\_NORMAL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VK_COMPUTE_OCCUPANCY_PRIORITY_NORMAL_NV.html)
- `VK_NV_COMPUTE_OCCUPANCY_PRIORITY_EXTENSION_NAME`
- `VK_NV_COMPUTE_OCCUPANCY_PRIORITY_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_COMPUTE\_OCCUPANCY\_PRIORITY\_PARAMETERS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_COMPUTE\_OCCUPANCY\_PRIORITY\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

> The extension only allows specification of occupancy priority for compute workloads, however, the priorities will also impact the prioritization of compute workloads relative to simultaneously executing graphics workloads. In such a scenario, the graphics workload may be thought of as executing at VK\_COMPUTE\_OCCUPANCY\_PRIORITY\_NORMAL\_NV priority, and so a simultaneously executing compute workload with VK\_COMPUTE\_OCCUPANCY\_PRIORITY\_HIGH\_NV occupancy priority will preferentially utilize available compute resources.

> Workloads specified with a higher priority may begin execution after workloads specified with a lower priority, at which point they may find GPU compute resources already occupied. So, while they will from that point forward preferentially occupy available compute resources, they may not ramp up to full occupancy until the already present lower priority work has reached a point where it can relinquish compute resources.
