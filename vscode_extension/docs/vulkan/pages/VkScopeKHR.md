[**VkScopeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeKHR.html) — Specify SPIR-V scope

Possible values for [VkScopeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeKHR.html) include:

```c
// Provided by VK_KHR_cooperative_matrix
typedef enum VkScopeKHR {
    VK_SCOPE_DEVICE_KHR = 1,
    VK_SCOPE_WORKGROUP_KHR = 2,
    VK_SCOPE_SUBGROUP_KHR = 3,
    VK_SCOPE_QUEUE_FAMILY_KHR = 5,
  // Provided by VK_NV_cooperative_matrix
    VK_SCOPE_DEVICE_NV = VK_SCOPE_DEVICE_KHR,
  // Provided by VK_NV_cooperative_matrix
    VK_SCOPE_WORKGROUP_NV = VK_SCOPE_WORKGROUP_KHR,
  // Provided by VK_NV_cooperative_matrix
    VK_SCOPE_SUBGROUP_NV = VK_SCOPE_SUBGROUP_KHR,
  // Provided by VK_NV_cooperative_matrix
    VK_SCOPE_QUEUE_FAMILY_NV = VK_SCOPE_QUEUE_FAMILY_KHR,
} VkScopeKHR;
```

```c
// Provided by VK_NV_cooperative_matrix
// Equivalent to VkScopeKHR
typedef VkScopeKHR VkScopeNV;
```

## Description

- [VK\_SCOPE\_DEVICE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeNV.html) corresponds to SPIR-V `Device` scope.
- [VK\_SCOPE\_WORKGROUP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeNV.html) corresponds to SPIR-V `Workgroup` scope.
- [VK\_SCOPE\_SUBGROUP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeNV.html) corresponds to SPIR-V `Subgroup` scope.
- [VK\_SCOPE\_QUEUE\_FAMILY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeNV.html) corresponds to SPIR-V `QueueFamily` scope.

All enum values match the corresponding SPIR-V value.

## See Also

[VK\_KHR\_cooperative\_matrix](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_cooperative_matrix.html), [VK\_NV\_cooperative\_matrix](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cooperative_matrix.html), [VkCooperativeMatrixFlexibleDimensionsPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixFlexibleDimensionsPropertiesNV.html), [VkCooperativeMatrixPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixPropertiesKHR.html), [VkCooperativeMatrixPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixPropertiesNV.html), [VkPhysicalDeviceCooperativeMatrixInfo2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixInfo2EXT.html)
