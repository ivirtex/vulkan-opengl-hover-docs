[**VK_EXT_vertex_input_dynamic_state**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_vertex_input_dynamic_state.html) — device extension

## Description

One of the states that contributes to the combinatorial explosion of pipeline state objects that need to be created, is the vertex input binding and attribute descriptions. By allowing them to be dynamic applications may reduce the number of pipeline objects they need to create.

This extension adds dynamic state support for what is normally static state in [VkPipelineVertexInputStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineVertexInputStateCreateInfo.html).

## New Commands

- [vkCmdSetVertexInputEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetVertexInputEXT.html)

## New Structures

- [VkVertexInputAttributeDescription2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputAttributeDescription2EXT.html)
- [VkVertexInputBindingDescription2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputBindingDescription2EXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceVertexInputDynamicStateFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVertexInputDynamicStateFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_VERTEX_INPUT_DYNAMIC_STATE_EXTENSION_NAME`
- `VK_EXT_VERTEX_INPUT_DYNAMIC_STATE_SPEC_VERSION`
- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_VERTEX\_INPUT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VERTEX\_INPUT\_DYNAMIC\_STATE\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VERTEX\_INPUT\_ATTRIBUTE\_DESCRIPTION\_2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VERTEX\_INPUT\_BINDING\_DESCRIPTION\_2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
