[**VK_EXT_shader_ocp_microscaling_types**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_ocp_microscaling_types.html) — device extension

## Description

This extension enables support for the floating-point data types defined in the Open Compute Project (OCP) Microscaling Formats specification.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceShaderOCPMicroscalingTypesFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderOCPMicroscalingTypesFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_SHADER_OCP_MICROSCALING_TYPES_EXTENSION_NAME`
- `VK_EXT_SHADER_OCP_MICROSCALING_TYPES_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_OCP\_MICROSCALING\_TYPES\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_KHR\_cooperative\_matrix](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_cooperative_matrix.html) is supported:

- Extending [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html):

  - [VK\_COMPONENT\_TYPE\_FLOAT4\_E2M1\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_FLOAT6\_E2M3\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_FLOAT6\_E3M2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_FLOAT8\_UNSIGNED\_E8M0\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_MXINT8\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)

## New SPIR-V Capabilities

- [Float4EXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-Float4EXT)
- [Float6EXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-Float6EXT)
- [Float8UnsignedE8M0EXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-Float8UnsignedE8M0EXT)
- [MXInt8EXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-MXInt8EXT)
- [BitcastExtractEXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-BitcastExtractEXT)
