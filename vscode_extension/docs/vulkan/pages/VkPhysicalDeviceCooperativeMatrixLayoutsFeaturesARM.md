[**VkPhysicalDeviceCooperativeMatrixLayoutsFeaturesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixLayoutsFeaturesARM.html) — Structure describing whether ARM cooperative matrix memory layouts are supported

The `VkPhysicalDeviceCooperativeMatrixLayoutsFeaturesARM` structure is defined as:

```c
// Provided by VK_ARM_cooperative_matrix_layouts
typedef struct VkPhysicalDeviceCooperativeMatrixLayoutsFeaturesARM {
    VkStructureType sType;
    void* pNext;
    VkBool32 cooperativeMatrixArmLayouts;
} VkPhysicalDeviceCooperativeMatrixLayoutsFeaturesARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `cooperativeMatrixArmLayouts` specifies whether shader modules **can** declare the [`CooperativeMatrixLayoutsARM`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-CooperativeMatrixLayoutsARM) capability.

## Description

If the `VkPhysicalDeviceCooperativeMatrixLayoutsFeaturesARM` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceCooperativeMatrixLayoutsFeaturesARM`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_ARM\_cooperative\_matrix\_layouts](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_cooperative_matrix_layouts.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
