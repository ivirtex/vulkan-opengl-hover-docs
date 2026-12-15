[**VkPhysicalDeviceCooperativeMatrixMaintenance1FeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixMaintenance1FeaturesEXT.html) — Structure describing cooperative matrix features that can be supported by an implementation

The `VkPhysicalDeviceCooperativeMatrixMaintenance1FeaturesEXT` structure is defined as:

```c
// Provided by VK_EXT_cooperative_matrix_maintenance1
typedef struct VkPhysicalDeviceCooperativeMatrixMaintenance1FeaturesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 cooperativeMatrixProperties2;
    VkBool32 cooperativeMatrixReductions;
    VkBool32 cooperativeMatrixConversions;
    VkBool32 cooperativeMatrixPerElementOperations;
    VkBool32 cooperativeMatrixGetCoordinate;
} VkPhysicalDeviceCooperativeMatrixMaintenance1FeaturesEXT;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `cooperativeMatrixProperties2` indicates that the implementation supports the [vkGetPhysicalDeviceCooperativeMatrixProperties2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCooperativeMatrixProperties2EXT.html) command.
- `cooperativeMatrixReductions` indicates that the implementation supports the `CooperativeMatrixReductionsEXT` SPIR-V capability. This allows performing (row, column, 2x2, or all element) reductions on matrices.
- `cooperativeMatrixConversions` indicates that the implementation supports the `CooperativeMatrixConversionsEXT` SPIR-V capability. This allows converting accumulator matrices to A or B matrices.
- `cooperativeMatrixPerElementOperations` indicates that the implementation supports the `CooperativeMatrixPerElementOperationsEXT` SPIR-V capability. This allows performing element-wise operations on matrix elements using a callback function.
- `cooperativeMatrixGetCoordinate` indicates that the implementation supports the `CooperativeMatrixGetCoordinateEXT` SPIR-V capability. This allows querying locations for a matrix element.

## Description

If the `VkPhysicalDeviceCooperativeMatrixMaintenance1FeaturesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceCooperativeMatrixMaintenance1FeaturesEXT`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_cooperative\_matrix\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_cooperative_matrix_maintenance1.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
