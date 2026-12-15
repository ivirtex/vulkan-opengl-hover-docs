[**VkCooperativeVectorPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorPropertiesEXT.html) — Structure specifying cooperative vector properties

Each `VkCooperativeVectorPropertiesEXT` structure describes a single supported combination of types for a matrix-vector multiply (or multiply-add) operation (`OpCooperativeVectorMatrixMulEXT` or `OpCooperativeVectorMatrixMulAddEXT`). The same combination also applies to `OpCooperativeVectorMatrixMulNV` and `OpCooperativeVectorMatrixMulAddNV`.

The `VkCooperativeVectorPropertiesEXT` structure is defined as:

```c
// Provided by VK_EXT_cooperative_vector
typedef struct VkCooperativeVectorPropertiesEXT {
    VkStructureType sType;
    void* pNext;
    VkComponentTypeKHR inputType;
    VkComponentTypeKHR inputInterpretation;
    VkComponentTypeKHR matrixInterpretation;
    VkComponentTypeKHR biasInterpretation;
    VkComponentTypeKHR resultType;
    VkBool32 transpose;
} VkCooperativeVectorPropertiesEXT;
```

```c
// Provided by VK_NV_cooperative_vector
// Equivalent to VkCooperativeVectorPropertiesEXT
typedef VkCooperativeVectorPropertiesEXT VkCooperativeVectorPropertiesNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `inputType` is the component type of vector `Input`, of type [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html).
- `inputInterpretation` is the value of `InputInterpretation`, of type [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html).
- `matrixInterpretation` is the `ComponentType` of the type of `Matrix`, of type [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html). For the NV instructions, it is the value of `MatrixInterpretation`.
- `biasInterpretation` is a [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html) value. For `OpCooperativeVectorMatrixMulAddEXT`, it identifies the component type of `Bias`. For the NV instructions, it is the value of `BiasInterpretation`.
- `resultType` is the component type of `Result` `Type`, of type [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html).
- `transpose` is a boolean indicating whether transposition of optimal layout matrices is supported for this property entry.

## Description

[VK\_COMPONENT\_TYPE\_SINT8\_PACKED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) and [VK\_COMPONENT\_TYPE\_UINT8\_PACKED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) **must** not be used for members other than `inputInterpretation`.

The following combinations **must** be supported (each row is a required combination):

| inputType | inputInterpretation | matrixInterpretation | biasInterpretation | resultType |
|---|---|---|---|---|
| FLOAT16 | FLOAT16 | FLOAT16 | FLOAT16 | FLOAT16 |
| UINT32 | SINT8\_PACKED | SINT8 | SINT32 | SINT32 |
| SINT8 | SINT8 | SINT8 | SINT32 | SINT32 |
| FLOAT32 | SINT8 | SINT8 | SINT32 | SINT32 |
| FLOAT16 | FLOAT8\_E4M3 | FLOAT8\_E4M3 | FLOAT16 | FLOAT16 |
| FLOAT16 | FLOAT8\_E5M2 | FLOAT8\_E5M2 | FLOAT16 | FLOAT16 |

For `OpCooperativeVectorMatrixMulEXT`, `biasInterpretation` does not constrain the supported combination because that instruction has no bias.

## See Also

[VK\_EXT\_cooperative\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_cooperative_vector.html), [VK\_NV\_cooperative\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cooperative_vector.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPhysicalDeviceCooperativeVectorPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCooperativeVectorPropertiesEXT.html), [vkGetPhysicalDeviceCooperativeVectorPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCooperativeVectorPropertiesEXT.html)
