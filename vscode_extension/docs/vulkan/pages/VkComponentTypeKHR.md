[**VkComponentTypeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html) — Specify SPIR-V cooperative matrix or vector component type

Possible values for [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html) include:

```c
// Provided by VK_KHR_cooperative_matrix, VK_EXT_cooperative_vector, VK_NV_cooperative_vector
typedef enum VkComponentTypeKHR {
    VK_COMPONENT_TYPE_FLOAT16_KHR = 0,
    VK_COMPONENT_TYPE_FLOAT32_KHR = 1,
    VK_COMPONENT_TYPE_FLOAT64_KHR = 2,
    VK_COMPONENT_TYPE_SINT8_KHR = 3,
    VK_COMPONENT_TYPE_SINT16_KHR = 4,
    VK_COMPONENT_TYPE_SINT32_KHR = 5,
    VK_COMPONENT_TYPE_SINT64_KHR = 6,
    VK_COMPONENT_TYPE_UINT8_KHR = 7,
    VK_COMPONENT_TYPE_UINT16_KHR = 8,
    VK_COMPONENT_TYPE_UINT32_KHR = 9,
    VK_COMPONENT_TYPE_UINT64_KHR = 10,
  // Provided by VK_KHR_cooperative_matrix with VK_KHR_shader_bfloat16
    VK_COMPONENT_TYPE_BFLOAT16_KHR = 1000141000,
  // Provided by VK_KHR_cooperative_matrix with VK_EXT_shader_float8, VK_EXT_cooperative_vector
    VK_COMPONENT_TYPE_FLOAT8_E4M3_EXT = 1000491002,
  // Provided by VK_KHR_cooperative_matrix with VK_EXT_shader_float8, VK_EXT_cooperative_vector
    VK_COMPONENT_TYPE_FLOAT8_E5M2_EXT = 1000491003,
  // Provided by VK_KHR_cooperative_matrix with VK_EXT_shader_ocp_microscaling_types
    VK_COMPONENT_TYPE_FLOAT6_E2M3_EXT = 1000672000,
  // Provided by VK_KHR_cooperative_matrix with VK_EXT_shader_ocp_microscaling_types
    VK_COMPONENT_TYPE_FLOAT6_E3M2_EXT = 1000672001,
  // Provided by VK_KHR_cooperative_matrix with VK_EXT_shader_ocp_microscaling_types
    VK_COMPONENT_TYPE_FLOAT4_E2M1_EXT = 1000672002,
  // Provided by VK_KHR_cooperative_matrix with VK_EXT_shader_ocp_microscaling_types
    VK_COMPONENT_TYPE_FLOAT8_UNSIGNED_E8M0_EXT = 1000672003,
  // Provided by VK_KHR_cooperative_matrix with VK_EXT_shader_ocp_microscaling_types
    VK_COMPONENT_TYPE_MXINT8_EXT = 1000672004,
  // Provided by VK_EXT_cooperative_vector
    VK_COMPONENT_TYPE_SINT8_PACKED_EXT = 1000491000,
  // Provided by VK_EXT_cooperative_vector
    VK_COMPONENT_TYPE_UINT8_PACKED_EXT = 1000491001,
  // Provided by VK_NV_cooperative_matrix
    VK_COMPONENT_TYPE_FLOAT16_NV = VK_COMPONENT_TYPE_FLOAT16_KHR,
  // Provided by VK_NV_cooperative_matrix
    VK_COMPONENT_TYPE_FLOAT32_NV = VK_COMPONENT_TYPE_FLOAT32_KHR,
  // Provided by VK_NV_cooperative_matrix
    VK_COMPONENT_TYPE_FLOAT64_NV = VK_COMPONENT_TYPE_FLOAT64_KHR,
  // Provided by VK_NV_cooperative_matrix
    VK_COMPONENT_TYPE_SINT8_NV = VK_COMPONENT_TYPE_SINT8_KHR,
  // Provided by VK_NV_cooperative_matrix
    VK_COMPONENT_TYPE_SINT16_NV = VK_COMPONENT_TYPE_SINT16_KHR,
  // Provided by VK_NV_cooperative_matrix
    VK_COMPONENT_TYPE_SINT32_NV = VK_COMPONENT_TYPE_SINT32_KHR,
  // Provided by VK_NV_cooperative_matrix
    VK_COMPONENT_TYPE_SINT64_NV = VK_COMPONENT_TYPE_SINT64_KHR,
  // Provided by VK_NV_cooperative_matrix
    VK_COMPONENT_TYPE_UINT8_NV = VK_COMPONENT_TYPE_UINT8_KHR,
  // Provided by VK_NV_cooperative_matrix
    VK_COMPONENT_TYPE_UINT16_NV = VK_COMPONENT_TYPE_UINT16_KHR,
  // Provided by VK_NV_cooperative_matrix
    VK_COMPONENT_TYPE_UINT32_NV = VK_COMPONENT_TYPE_UINT32_KHR,
  // Provided by VK_NV_cooperative_matrix
    VK_COMPONENT_TYPE_UINT64_NV = VK_COMPONENT_TYPE_UINT64_KHR,
  // Provided by VK_NV_cooperative_vector
    VK_COMPONENT_TYPE_SINT8_PACKED_NV = VK_COMPONENT_TYPE_SINT8_PACKED_EXT,
  // Provided by VK_NV_cooperative_vector
    VK_COMPONENT_TYPE_UINT8_PACKED_NV = VK_COMPONENT_TYPE_UINT8_PACKED_EXT,
  // Provided by VK_NV_cooperative_vector
    VK_COMPONENT_TYPE_FLOAT_E4M3_NV = VK_COMPONENT_TYPE_FLOAT8_E4M3_EXT,
  // Provided by VK_NV_cooperative_vector
    VK_COMPONENT_TYPE_FLOAT_E5M2_NV = VK_COMPONENT_TYPE_FLOAT8_E5M2_EXT,
} VkComponentTypeKHR;
```

```c
// Provided by VK_NV_cooperative_matrix
// Equivalent to VkComponentTypeKHR
typedef VkComponentTypeKHR VkComponentTypeNV;
```

## Description

- [VK\_COMPONENT\_TYPE\_FLOAT16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeFloat` 16.
- [VK\_COMPONENT\_TYPE\_FLOAT32\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeFloat` 32.
- [VK\_COMPONENT\_TYPE\_FLOAT64\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeFloat` 64.
- [VK\_COMPONENT\_TYPE\_SINT8\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeInt` 8 0/1.
- [VK\_COMPONENT\_TYPE\_SINT16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeInt` 16 0/1.
- [VK\_COMPONENT\_TYPE\_SINT32\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeInt` 32 0/1.
- [VK\_COMPONENT\_TYPE\_SINT64\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeInt` 64 0/1.
- [VK\_COMPONENT\_TYPE\_UINT8\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeInt` 8 0/1.
- [VK\_COMPONENT\_TYPE\_UINT16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeInt` 16 0/1.
- [VK\_COMPONENT\_TYPE\_UINT32\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeInt` 32 0/1.
- [VK\_COMPONENT\_TYPE\_UINT64\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeInt` 64 0/1.
- [VK\_COMPONENT\_TYPE\_BFLOAT16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeFloat` 16 BFloat16KHR.
- [VK\_COMPONENT\_TYPE\_SINT8\_PACKED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to four 8-bit signed integers packed in a 32-bit unsigned integer.
- [VK\_COMPONENT\_TYPE\_UINT8\_PACKED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to four 8-bit unsigned integers packed in a 32-bit unsigned integer.
- [VK\_COMPONENT\_TYPE\_FLOAT8\_E4M3\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeFloat` 8 Float8E4M3EXT.
- [VK\_COMPONENT\_TYPE\_FLOAT8\_E5M2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeFloat` 8 Float8E5M2EXT.
- [VK\_COMPONENT\_TYPE\_FLOAT6\_E2M3\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeFloat` 6 Float6E2M3EXT.
- [VK\_COMPONENT\_TYPE\_FLOAT6\_E3M2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeFloat` 6 Float6E3M2EXT.
- [VK\_COMPONENT\_TYPE\_FLOAT4\_E2M1\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeFloat` 4 Float4E2M1EXT.
- [VK\_COMPONENT\_TYPE\_FLOAT8\_UNSIGNED\_E8M0\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeFloat` 8 Float8UnsignedE8M0EXT.
- [VK\_COMPONENT\_TYPE\_MXINT8\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) corresponds to SPIR-V `OpTypeFloat` 8 MXInt8EXT.

## See Also

[VK\_EXT\_cooperative\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_cooperative_vector.html), [VK\_KHR\_cooperative\_matrix](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_cooperative_matrix.html), [VK\_NV\_cooperative\_matrix](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cooperative_matrix.html), [VK\_NV\_cooperative\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cooperative_vector.html), [VkConvertCooperativeVectorMatrixInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConvertCooperativeVectorMatrixInfoEXT.html), [VkCooperativeMatrixFlexibleDimensionsPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixFlexibleDimensionsPropertiesNV.html), [VkCooperativeMatrixProperties2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixProperties2EXT.html), [VkCooperativeMatrixPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixPropertiesKHR.html), [VkCooperativeMatrixPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixPropertiesNV.html), [VkCooperativeVectorPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorPropertiesEXT.html)
