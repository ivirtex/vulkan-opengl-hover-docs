[**VkCommandPoolResetFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolResetFlagBits.html) — Bitmask controlling behavior of a command pool reset

Bits which **can** be set in [vkResetCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetCommandPool.html)::`flags`, controlling the reset operation, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkCommandPoolResetFlagBits {
    VK_COMMAND_POOL_RESET_RELEASE_RESOURCES_BIT = 0x00000001,
} VkCommandPoolResetFlagBits;
```

## Description

- [VK\_COMMAND\_POOL\_RESET\_RELEASE\_RESOURCES\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolResetFlagBits.html) specifies that resetting a command pool recycles all of the resources from the command pool back to the system.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandPoolResetFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolResetFlags.html)
