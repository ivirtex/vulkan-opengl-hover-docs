[**VkPhysicalDevicePushConstantBankPropertiesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePushConstantBankPropertiesNV.html) — Structure describing push constant bank properties

The `VkPhysicalDevicePushConstantBankPropertiesNV` structure is defined as:

```c
// Provided by VK_NV_push_constant_bank
typedef struct VkPhysicalDevicePushConstantBankPropertiesNV {
    VkStructureType sType;
    void* pNext;
    uint32_t maxGraphicsPushConstantBanks;
    uint32_t maxComputePushConstantBanks;
    uint32_t maxGraphicsPushDataBanks;
    uint32_t maxComputePushDataBanks;
} VkPhysicalDevicePushConstantBankPropertiesNV;
```

## Members

This structure describes the following implementation-dependent limits:

## Description

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maxGraphicsPushConstantBanks` indicates the maximum number of push constant banks supported for graphics pipelines when used with non-descriptor heap scenarios.
- `maxComputePushConstantBanks` indicates the maximum number of push constant banks supported for compute pipelines when used with non-descriptor heap scenarios.
- `maxGraphicsPushDataBanks` indicates the maximum number of push data banks supported for graphics pipelines when using descriptor heaps.
- `maxComputePushDataBanks` indicates the maximum number of push data banks supported for compute pipelines when using descriptor heaps.

The size of each push constant bank is limited by [`maxPushConstantsSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxPushConstantsSize) when used in non-descriptor heap scenarios, and by [`maxPushDataSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxPushDataSize) when using descriptor heaps. These size limits apply to each bank individually, so the total amount of push data accessible to a shader is the sum over the banks it uses.

If the `VkPhysicalDevicePushConstantBankPropertiesNV` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

> The number of banks available for descriptor heap usage (`maxGraphicsPushDataBanks` and `maxComputePushDataBanks`) is equal or greater than the number of banks available for non-descriptor heap usage (`maxGraphicsPushConstantBanks` and `maxComputePushConstantBanks`).
>
> For graphics shaders, both descriptor heap and non-descriptor heap limits are greater than 1. For compute shaders, the number of banks is greater than or equal to 1.

## See Also

[VK\_NV\_push\_constant\_bank](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_push_constant_bank.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
