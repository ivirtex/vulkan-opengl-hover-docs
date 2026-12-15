[**VkTensorUsageFlagBitsARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorUsageFlagBitsARM.html) — Bitmask specifying allowed usage of a tensor

Bits which **can** be set in [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`usage`, specifying usage behavior of a tensor, are:

```c
// Provided by VK_ARM_tensors
// Flag bits for VkTensorUsageFlagBitsARM
typedef VkFlags64 VkTensorUsageFlagBitsARM;
static const VkTensorUsageFlagBitsARM VK_TENSOR_USAGE_SHADER_BIT_ARM = 0x00000002ULL;
static const VkTensorUsageFlagBitsARM VK_TENSOR_USAGE_TRANSFER_SRC_BIT_ARM = 0x00000004ULL;
static const VkTensorUsageFlagBitsARM VK_TENSOR_USAGE_TRANSFER_DST_BIT_ARM = 0x00000008ULL;
static const VkTensorUsageFlagBitsARM VK_TENSOR_USAGE_IMAGE_ALIASING_BIT_ARM = 0x00000010ULL;
// Provided by VK_ARM_data_graph
static const VkTensorUsageFlagBitsARM VK_TENSOR_USAGE_DATA_GRAPH_BIT_ARM = 0x00000020ULL;
```

## Description

- [VK\_TENSOR\_USAGE\_SHADER\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorUsageFlagBitsARM.html) specifies that the tensor **can** be used to create a `VkTensorViewARM` suitable for occupying a `VkDescriptorSet` slot of type [VK\_DESCRIPTOR\_TYPE\_TENSOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) accessed by shader stages.
- [VK\_TENSOR\_USAGE\_TRANSFER\_SRC\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorUsageFlagBitsARM.html) specifies that the tensor **can** be used as the source of a *transfer command* (see the definition of [VK\_PIPELINE\_STAGE\_TRANSFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)).
- [VK\_TENSOR\_USAGE\_TRANSFER\_DST\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorUsageFlagBitsARM.html) specifies that the tensor **can** be used as the destination of a transfer command.
- [VK\_TENSOR\_USAGE\_IMAGE\_ALIASING\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorUsageFlagBitsARM.html) specifies that the tensor **can** be bound to a range of memory aliased with an image created with [VK\_IMAGE\_TILING\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html). See [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-memory-aliasing](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-memory-aliasing) for a complete set of rules for tensor/image aliasing.
- [VK\_TENSOR\_USAGE\_DATA\_GRAPH\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorUsageFlagBitsARM.html) specifies that the tensor **can** be used to create a `VkTensorViewARM` suitable for occupying a `VkDescriptorSet` slot of type [VK\_DESCRIPTOR\_TYPE\_TENSOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) accessed by [data graph pipelines](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#graphs-pipelines).

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkTensorUsageFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorUsageFlagsARM.html)
