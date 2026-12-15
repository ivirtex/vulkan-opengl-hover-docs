[**VK_VALVE_shader_mixed_float_dot_product**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VALVE_shader_mixed_float_dot_product.html) — device extension

## Description

This extension enables support for mixed precision dot product accumulate operations in shaders as defined in `SPV_VALVE_mixed_float_dot_product`.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceShaderMixedFloatDotProductFeaturesVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderMixedFloatDotProductFeaturesVALVE.html)

## New Enum Constants

- `VK_VALVE_SHADER_MIXED_FLOAT_DOT_PRODUCT_EXTENSION_NAME`
- `VK_VALVE_SHADER_MIXED_FLOAT_DOT_PRODUCT_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_MIXED\_FLOAT\_DOT\_PRODUCT\_FEATURES\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New SPIR-V Capabilities

- [DotProductFloat16AccFloat32VALVE](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-DotProductFloat16AccFloat32VALVE)
- [DotProductFloat16AccFloat16VALVE](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-DotProductFloat16AccFloat16VALVE)
- [DotProductBFloat16AccVALVE](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-DotProductBFloat16AccVALVE)
- [DotProductFloat8AccFloat32VALVE](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-DotProductFloat8AccFloat32VALVE)
