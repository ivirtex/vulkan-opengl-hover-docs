[**VkTensorMemoryRequirementsInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorMemoryRequirementsInfoARM.html) — Structure specifying memory requirements

The `VkTensorMemoryRequirementsInfoARM` structure is defined as:

```c
// Provided by VK_ARM_tensors
typedef struct VkTensorMemoryRequirementsInfoARM {
    VkStructureType sType;
    const void* pNext;
    VkTensorARM tensor;
} VkTensorMemoryRequirementsInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `tensor` is the tensor to query.

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorARM.html), [vkGetTensorMemoryRequirementsARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetTensorMemoryRequirementsARM.html)
