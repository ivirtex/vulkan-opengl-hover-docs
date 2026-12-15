[**VkPhysicalDeviceCooperativeMatrixInfo2EXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixInfo2EXT.html) — Structure specifying cooperative matrix properties info

The `VkPhysicalDeviceCooperativeMatrixInfo2EXT` structure is defined as:

```c
// Provided by VK_EXT_cooperative_matrix_maintenance1
typedef struct VkPhysicalDeviceCooperativeMatrixInfo2EXT {
    VkStructureType sType;
    const void* pNext;
    VkScopeKHR scope;
    uint32_t invocations;
    uint32_t subgroupSize;
    VkCooperativeMatrixFlagsEXT flags;
} VkPhysicalDeviceCooperativeMatrixInfo2EXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `scope` is the scope of the matrices, of type [VkScopeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeKHR.html).
- `invocations` is the number of invocations within the local workgroup. `invocations` is ignored unless `scope` is [VK\_SCOPE\_WORKGROUP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeNV.html).
- `subgroupSize` is the size of the subgroup.
- `flags` is a bitmask of [VkCooperativeMatrixFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixFlagBitsEXT.html) selecting which class of matrix properties are being queried.

## Description

If `subgroupSize` is equal to `0`, then the properties returned will be valid for use with shaders that execute with a varying subgroup size, and the returned properties are not guaranteed to be valid for any specific effective subgroup size.

If `scope` is [VK\_SCOPE\_WORKGROUP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeNV.html), `invocations` specifies the number of invocations in the local workgroup, otherwise the properties returned will be valid for all supported local workgroup sizes.

> If `scope` is [VK\_SCOPE\_WORKGROUP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeNV.html) scope, the retrieved properties will only be valid for shaders in which `invocations` is a multiple of the shader’s effective subgroup size.

> The intended usage of `subgroupSize` is:
>
> - If the matrix will be used with a pipeline that enables [VK\_PIPELINE\_SHADER\_STAGE\_CREATE\_ALLOW\_VARYING\_SUBGROUP\_SIZE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateFlagBits.html) or a shader that enables [VK\_SHADER\_CREATE\_ALLOW\_VARYING\_SUBGROUP\_SIZE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateFlagBitsEXT.html), or a SPIR-V module version 1.6 or later with no required subgroup size specified, the application should query the properties with `subgroupSize` equal to `0`, since the effective subgroup size is not known at pipeline creation time.
> - If the matrix will be used with a shader whose subgroup size is forced via [VkPipelineShaderStageRequiredSubgroupSizeCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageRequiredSubgroupSizeCreateInfo.html), or [VkShaderRequiredSubgroupSizeCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderRequiredSubgroupSizeCreateInfoEXT.html) for shader objects, the application should query with `subgroupSize` equal to the required value.
> - Otherwise (the SPIR-V module version is less than 1.6, and the shader neither requests a specific subgroup size nor allows it to vary), the effective subgroup size is [VkPhysicalDeviceSubgroupProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupProperties.html)::`subgroupSize`, and the application should query with that value.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixInfo2EXT.html#_description)

## See Also

[VK\_EXT\_cooperative\_matrix\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_cooperative_matrix_maintenance1.html), [VkCooperativeMatrixFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixFlagsEXT.html), [VkScopeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPhysicalDeviceCooperativeMatrixProperties2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCooperativeMatrixProperties2EXT.html)
