[**VkPhysicalDeviceMultiLevelAccelerationStructureFeaturesAMDX**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMultiLevelAccelerationStructureFeaturesAMDX.html) — Structure describing multi level acceleration structure features that can be supported by an implementation

The `VkPhysicalDeviceMultiLevelAccelerationStructureFeaturesAMDX` structure is defined as:

```c
// Provided by VK_AMDX_multi_level_acceleration_structure
typedef struct VkPhysicalDeviceMultiLevelAccelerationStructureFeaturesAMDX {
    VkStructureType sType;
    void* pNext;
    VkBool32 multiLevelAccelerationStructure;
} VkPhysicalDeviceMultiLevelAccelerationStructureFeaturesAMDX;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `multiLevelAccelerationStructure` specifies whether the implementation supports multi level acceleration structures.

## Description

If the `VkPhysicalDeviceMultiLevelAccelerationStructureFeaturesAMDX` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceMultiLevelAccelerationStructureFeaturesAMDX`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_AMDX\_multi\_level\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMDX_multi_level_acceleration_structure.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
