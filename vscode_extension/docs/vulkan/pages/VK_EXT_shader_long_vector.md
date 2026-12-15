[**VK_EXT_shader_long_vector**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_long_vector.html) — device extension

## Description

This extension adds support for using vector types with more than four components in SPIR-V.

Long vector types are defined by the [`SPV_EXT_long_vector`](https://github.khronos.org/SPIRV-Registry/extensions/EXT/SPV_EXT_long_vector.html) SPIR-V extension and can be used with the [`GL_EXT_long_vector`](https://github.com/KhronosGroup/GLSL/blob/main/extensions/ext/GLSL_EXT_long_vector.txt) GLSL extension.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceShaderLongVectorFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderLongVectorFeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceShaderLongVectorPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderLongVectorPropertiesEXT.html)

## New Enum Constants

- `VK_EXT_SHADER_LONG_VECTOR_EXTENSION_NAME`
- `VK_EXT_SHADER_LONG_VECTOR_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_LONG\_VECTOR\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_LONG\_VECTOR\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New SPIR-V Capabilities

- [LongVectorEXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-LongVectorEXT)
