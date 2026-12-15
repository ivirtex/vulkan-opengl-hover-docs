[**VkTensorCreateInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html) — Structure specifying the parameters of a newly created tensor object

The [VkTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html) structure is defined as:

```c
// Provided by VK_ARM_tensors
typedef struct VkTensorCreateInfoARM {
    VkStructureType sType;
    const void* pNext;
    VkTensorCreateFlagsARM flags;
    const VkTensorDescriptionARM* pDescription;
    VkSharingMode sharingMode;
    uint32_t queueFamilyIndexCount;
    const uint32_t* pQueueFamilyIndices;
} VkTensorCreateInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkTensorCreateFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateFlagBitsARM.html) describing additional parameters of the tensor.
- `pDescription` is a pointer to an instance of [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html) describing the tensor.
- `sharingMode` is a [VkSharingMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html) value specifying the sharing mode of the tensor when it will be accessed by multiple queue families.
- `queueFamilyIndexCount` is the number of entries in the `pQueueFamilyIndices` array.
- `pQueueFamilyIndices` is a list of queue families that will access this tensor (ignored if `sharingMode` is not [VK\_SHARING\_MODE\_CONCURRENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html)).

## Description

To determine the set of valid `usage` bits for a given tensor format, call [vkGetPhysicalDeviceFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties2.html) with [VkTensorFormatPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorFormatPropertiesARM.html) in the `pNext` chain.

### Tensor Creation Limits

Valid values for some tensor creation parameters are limited by a numerical upper bound or by inclusion in a bitset.

Several limiting values are defined below. The limiting values are referenced by the relevant valid usage statements of `VkTensorCreateInfoARM`.

- Let the uint64\_t tensorElements define the number of data elements in the tensor computed as the product of all `VkTensorCreateInfoARM`::`pDescription->pDimensions`\[i] for i between 0 and `VkTensorCreateInfoARM`::`pDescription->dimensionCount` - 1.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html#_description)

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkDeviceTensorMemoryRequirementsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceTensorMemoryRequirementsARM.html), [VkSharingMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkTensorCreateFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateFlagsARM.html), [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html), [vkCreateTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateTensorARM.html)
