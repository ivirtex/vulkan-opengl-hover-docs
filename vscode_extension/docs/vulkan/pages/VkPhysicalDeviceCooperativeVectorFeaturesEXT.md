[**VkPhysicalDeviceCooperativeVectorFeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeVectorFeaturesEXT.html) — Structure describing cooperative vector features that can be supported by an implementation

The `VkPhysicalDeviceCooperativeVectorFeaturesEXT` structure is defined as:

```c
// Provided by VK_EXT_cooperative_vector
typedef struct VkPhysicalDeviceCooperativeVectorFeaturesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 cooperativeVector;
    VkBool32 cooperativeVectorTraining;
    VkBool32 cooperativeVectorRobustBufferAccess;
} VkPhysicalDeviceCooperativeVectorFeaturesEXT;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `cooperativeVector` indicates that the implementation supports the `CooperativeVectorEXT` SPIR-V capability.
- `cooperativeVectorTraining` indicates that the implementation supports the `CooperativeVectorTrainingEXT` SPIR-V capability.
- `cooperativeVectorRobustBufferAccess` indicates that the implementation supports [robust buffer access](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-robust-buffer-access) for SPIR-V `OpCooperativeVectorMatrixLoadEXT` and `OpCooperativeVectorMatrixAccumulateEXT` instructions.

## Description

If the `VkPhysicalDeviceCooperativeVectorFeaturesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceCooperativeVectorFeaturesEXT`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_cooperative\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_cooperative_vector.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
