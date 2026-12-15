[**VkCooperativeMatrixPropertiesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixPropertiesNV.html) — Structure specifying cooperative matrix properties

The `VkCooperativeMatrixPropertiesNV` structure is defined as:

```c
// Provided by VK_NV_cooperative_matrix
typedef struct VkCooperativeMatrixPropertiesNV {
    VkStructureType sType;
    void* pNext;
    uint32_t MSize;
    uint32_t NSize;
    uint32_t KSize;
    VkComponentTypeNV AType;
    VkComponentTypeNV BType;
    VkComponentTypeNV CType;
    VkComponentTypeNV DType;
    VkScopeNV scope;
} VkCooperativeMatrixPropertiesNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `MSize` is the number of rows in matrices A, C, and D.
- `KSize` is the number of columns in matrix A and rows in matrix B.
- `NSize` is the number of columns in matrices B, C, D.
- `AType` is the component type of matrix A, of type [VkComponentTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html).
- `BType` is the component type of matrix B, of type [VkComponentTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html).
- `CType` is the component type of matrix C, of type [VkComponentTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html).
- `DType` is the component type of matrix D, of type [VkComponentTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html).
- `scope` is the scope of all the matrix types, of type [VkScopeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeNV.html).

## Description

If some types are preferred over other types (e.g. for performance), they **should** appear earlier in the list enumerated by [vkGetPhysicalDeviceCooperativeMatrixPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCooperativeMatrixPropertiesNV.html).

At least one entry in the list **must** have power of two values for all of `MSize`, `KSize`, and `NSize`.

## See Also

[VK\_NV\_cooperative\_matrix](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cooperative_matrix.html), [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html), [VkScopeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPhysicalDeviceCooperativeMatrixPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCooperativeMatrixPropertiesNV.html)
