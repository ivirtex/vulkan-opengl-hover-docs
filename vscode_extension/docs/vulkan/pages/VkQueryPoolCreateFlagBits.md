[**VkQueryPoolCreateFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateFlagBits.html) — Bitmask specifying query pool properties

Bits which **can** be set in [VkQueryPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfo.html)::`flags`, specifying options for query pools, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkQueryPoolCreateFlagBits {
  // Provided by VK_KHR_maintenance9
    VK_QUERY_POOL_CREATE_RESET_BIT_KHR = 0x00000001,
} VkQueryPoolCreateFlagBits;
```

## Description

- [VK\_QUERY\_POOL\_CREATE\_RESET\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateFlagBits.html) specifies that queries in the query pool are initialized on creation and do not need to be reset before first use.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkQueryPoolCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateFlags.html)
