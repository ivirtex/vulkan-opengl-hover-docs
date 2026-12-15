[**VkExternalMemoryTensorCreateInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryTensorCreateInfoARM.html) — Specify that a tensor may be backed by external memory

To define a set of external memory handle types that **may** be used as backing store for a tensor, add a [VkExternalMemoryTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryTensorCreateInfoARM.html) structure to the `pNext` chain of the [VkTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html) structure.

The `VkExternalMemoryTensorCreateInfoARM` structure is defined as:

```c
// Provided by VK_ARM_tensors
typedef struct VkExternalMemoryTensorCreateInfoARM {
    VkStructureType sType;
    const void* pNext;
    VkExternalMemoryHandleTypeFlags handleTypes;
} VkExternalMemoryTensorCreateInfoARM;
```

## Members

> A `VkExternalMemoryTensorCreateInfoARM` structure with a non-zero `handleTypes` field must be included in the creation parameters for a tensor that will be bound to memory that is either exported or imported.

## Description

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `handleTypes` is zero or a bitmask of [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html) specifying one or more external memory handle types.

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkExternalMemoryHandleTypeFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
