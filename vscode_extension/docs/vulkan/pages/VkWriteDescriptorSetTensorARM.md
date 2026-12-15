[**VkWriteDescriptorSetTensorARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSetTensorARM.html) — Structure specifying descriptor tensor info

The `VkWriteDescriptorSetTensorARM` structure is defined as:

```c
// Provided by VK_ARM_tensors
typedef struct VkWriteDescriptorSetTensorARM {
    VkStructureType sType;
    const void* pNext;
    uint32_t tensorViewCount;
    const VkTensorViewARM* pTensorViews;
} VkWriteDescriptorSetTensorARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `tensorViewCount` is the number of elements in `pTensorViews`.
- `pTensorViews` are the tensor views that will be used to update the descriptor set.

### Valid Usage

- If the [`nullDescriptor`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-nullDescriptor) feature is not enabled, each element of `pTensorViews` **must** not be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html)

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkTensorViewARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewARM.html)
