[**VkPhysicalDeviceCooperativeMatrixDecodeVectorFeaturesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixDecodeVectorFeaturesNV.html) — Structure describing cooperative matrix decode vector features that can be supported by an implementation

The `VkPhysicalDeviceCooperativeMatrixDecodeVectorFeaturesNV` structure is defined as:

```c
// Provided by VK_NV_cooperative_matrix_decode_vector
typedef struct VkPhysicalDeviceCooperativeMatrixDecodeVectorFeaturesNV {
    VkStructureType sType;
    void* pNext;
    VkBool32 cooperativeMatrixDecodeVector;
} VkPhysicalDeviceCooperativeMatrixDecodeVectorFeaturesNV;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `cooperativeMatrixDecodeVector` indicates that the implementation supports the `CooperativeMatrixDecodeVectorNV` SPIR-V capability. This allows `OpCooperativeMatrixLoadTensorNV` to use an optional **DecodeVectorFunc** operand to decode multiple block-adjacent elements per callback, as defined in `SPV_NV_cooperative_matrix_decode_vector`.

## Description

If the `VkPhysicalDeviceCooperativeMatrixDecodeVectorFeaturesNV` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceCooperativeMatrixDecodeVectorFeaturesNV`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_NV\_cooperative\_matrix\_decode\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cooperative_matrix_decode_vector.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
