[**vkCreateTensorARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateTensorARM.html) — Create a new tensor object

To create tensors, call:

```c
// Provided by VK_ARM_tensors
VkResult vkCreateTensorARM(
    VkDevice device,
    const VkTensorCreateInfoARM* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkTensorARM* pTensor);
```

## Parameters

- `device` is the logical device that creates the tensor.
- `pCreateInfo` is a pointer to a [VkTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html) structure containing parameters to be used to create the tensor.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pTensor` is a pointer to a [VkTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorARM.html) handle in which the resulting tensor object is returned.

### Valid Usage

- The [`tensors`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-tensors) feature **must** be enabled

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorARM.html), [VkTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html)
