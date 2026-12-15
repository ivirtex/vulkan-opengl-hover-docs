[**vkGetTensorMemoryRequirementsARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetTensorMemoryRequirementsARM.html) — Returns the memory requirements for specified Vulkan object

To determine the memory requirements for a tensor resource, call:

```c
// Provided by VK_ARM_tensors
void vkGetTensorMemoryRequirementsARM(
    VkDevice device,
    const VkTensorMemoryRequirementsInfoARM* pInfo,
    VkMemoryRequirements2* pMemoryRequirements);
```

## Parameters

- `device` is the logical device that owns the tensor.
- `pInfo` is a pointer to a [VkTensorMemoryRequirementsInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorMemoryRequirementsInfoARM.html) structure containing parameters required for the memory requirements query.
- `pMemoryRequirements` is a pointer to a [VkMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements2.html) structure in which the memory requirements of the tensor object are returned.

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements2.html), [VkTensorMemoryRequirementsInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorMemoryRequirementsInfoARM.html)
