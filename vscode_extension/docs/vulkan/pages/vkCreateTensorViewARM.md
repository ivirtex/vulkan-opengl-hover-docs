[**vkCreateTensorViewARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateTensorViewARM.html) — Create an tensor view from an existing tensor

To create a tensor view, call:

```c
// Provided by VK_ARM_tensors
VkResult vkCreateTensorViewARM(
    VkDevice device,
    const VkTensorViewCreateInfoARM* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkTensorViewARM* pView);
```

## Parameters

- `device` is the logical device that creates the tensor view.
- `pCreateInfo` is a pointer to an instance of the `VkTensorViewCreateInfoARM` structure containing parameters to be used to create the tensor view.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pView` is a pointer to a [VkTensorViewARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewARM.html) handle in which the resulting tensor view object is returned.

## Description

Some of the tensor creation parameters are inherited by the view. In particular, other than format, the tensor view creation inherits all other parameters from the tensor.

The remaining parameters are contained in `pCreateInfo`.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkTensorViewARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewARM.html), [VkTensorViewCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateInfoARM.html)
