[**VK_NV_per_stage_descriptor_set**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_per_stage_descriptor_set.html) — device extension

## Description

This extension introduces a new descriptor set layout creation flag that allows bindings in a descriptor set to be scoped to each shader stage. This means that shaders bound at the same time **may** use completely different descriptor set layouts without any restrictions on compatibility, and that the descriptor limits that would otherwise apply to the union of all stages together instead apply to each stage individually. It also means that descriptors shared by multiple stages **must** be bound to each stage or set of stages that use a unique descriptor set layout using their specific per stage descriptor set layout(s).

This extension also allows each of the new descriptor binding functions from VK\_KHR\_maintenance6 to have their [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html) member be optionally set to [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), in which case the pipeline layout information is taken from a [VkPipelineLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateInfo.html) structure in the `pNext` chain. This enables descriptors to be directly bound using descriptor set layouts without applications needing to create and manage [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html) objects at command recording time.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevicePerStageDescriptorSetFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePerStageDescriptorSetFeaturesNV.html)

## New Enum Constants

- `VK_NV_PER_STAGE_DESCRIPTOR_SET_EXTENSION_NAME`
- `VK_NV_PER_STAGE_DESCRIPTOR_SET_SPEC_VERSION`
- Extending [VkDescriptorSetLayoutCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html):

  - [VK\_DESCRIPTOR\_SET\_LAYOUT\_CREATE\_PER\_STAGE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PER\_STAGE\_DESCRIPTOR\_SET\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
