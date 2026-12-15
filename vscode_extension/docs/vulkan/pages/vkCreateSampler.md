[**vkCreateSampler**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateSampler.html) — Create a new sampler object

To create a sampler object, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkCreateSampler(
    VkDevice device,
    const VkSamplerCreateInfo* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkSampler* pSampler);
```

## Parameters

- `device` is the logical device that creates the sampler.
- `pCreateInfo` is a pointer to a [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html) structure specifying the state of the sampler object.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pSampler` is a pointer to a [VkSampler](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampler.html) handle in which the resulting sampler object is returned.

### Valid Usage

- `device` **must** support at least one queue family with one of the [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) or [VK\_QUEUE\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) capabilities
- There **must** be less than [VkPhysicalDeviceLimits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLimits.html)::`maxSamplerAllocationCount` [VkSampler](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampler.html) objects currently created on the device
- If there are any pipelines or shaders with embedded samplers currently created on the device, there **must** be less than ([`maxSamplerAllocationCount`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxSamplerAllocationCount) - ([`minSamplerHeapReservedRangeWithEmbedded`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-minSamplerHeapReservedRangeWithEmbedded) / [`samplerDescriptorSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-samplerDescriptorSize))) [VkSampler](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampler.html) objects currently created on the device

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INVALID_OPAQUE_CAPTURE_ADDRESS_KHR`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkSampler](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampler.html), [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)
