[**VkMemoryDedicatedAllocateInfoTensorARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDedicatedAllocateInfoTensorARM.html) — Specify a dedicated memory allocation tensor resource

If the `pNext` chain includes a `VkMemoryDedicatedAllocateInfoTensorARM` structure, then that structure includes a handle of the sole tensor resource that the memory **can** be bound to.

The `VkMemoryDedicatedAllocateInfoTensorARM` structure is defined as:

```c
// Provided by VK_ARM_tensors
typedef struct VkMemoryDedicatedAllocateInfoTensorARM {
    VkStructureType sType;
    const void* pNext;
    VkTensorARM tensor;
} VkMemoryDedicatedAllocateInfoTensorARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `tensor` is a handle of a tensor which this memory will be bound to.

### Valid Usage

- `VkMemoryAllocateInfo`::`allocationSize` **must** equal the `VkMemoryRequirements`::`size` of the tensor
- If [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html) defines a memory import operation with handle type [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_OPAQUE\_FD\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html), the memory being imported **must** also be a dedicated tensor allocation and `tensor` **must** be identical to the tensor associated with the imported memory

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorARM.html)
