[**vkGetPipelineIndirectDeviceAddressNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelineIndirectDeviceAddressNV.html) — Get pipeline's 64-bit device address

To query a compute pipeline’s 64-bit device address, call:

```c
// Provided by VK_NV_device_generated_commands_compute
VkDeviceAddress vkGetPipelineIndirectDeviceAddressNV(
    VkDevice device,
    const VkPipelineIndirectDeviceAddressInfoNV* pInfo);
```

## Parameters

- `device` is the logical device on which the pipeline was created.
- `pInfo` is a pointer to a [VkPipelineIndirectDeviceAddressInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineIndirectDeviceAddressInfoNV.html) structure specifying the pipeline to retrieve the address for.

### Valid Usage

- The [`VkPhysicalDeviceDeviceGeneratedCommandsComputeFeaturesNV`::`deviceGeneratedComputePipelines`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-deviceGeneratedComputePipelines) feature **must** be enabled

## See Also

[VK\_NV\_device\_generated\_commands\_compute](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands_compute.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPipelineIndirectDeviceAddressInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineIndirectDeviceAddressInfoNV.html)
