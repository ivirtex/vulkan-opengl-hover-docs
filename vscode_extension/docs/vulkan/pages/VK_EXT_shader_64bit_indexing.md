[**VK_EXT_shader_64bit_indexing**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_64bit_indexing.html) — device extension

## Description

This extension relaxes the maxStorageBufferRange limit, allowing more than 4GB to be accessed through a buffer binding (or through a buffer device address). It adds pipeline and shader creation flags that request 64-bit addressing support, and [defines](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-64bindexing) which addressing calculations use 64 bits of range.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceShader64BitIndexingFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShader64BitIndexingFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_SHADER_64BIT_INDEXING_EXTENSION_NAME`
- `VK_EXT_SHADER_64BIT_INDEXING_SPEC_VERSION`
- Extending [VkPipelineCreateFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2.html):

  - [VK\_PIPELINE\_CREATE\_2\_64\_BIT\_INDEXING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html)
- Extending [VkShaderCreateFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateFlagBitsEXT.html):

  - [VK\_SHADER\_CREATE\_64\_BIT\_INDEXING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateFlagBitsEXT.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_64\_BIT\_INDEXING\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
