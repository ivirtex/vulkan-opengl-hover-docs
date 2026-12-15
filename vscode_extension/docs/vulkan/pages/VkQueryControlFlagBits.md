[**VkQueryControlFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryControlFlagBits.html) — Bitmask specifying constraints on a query

Bits which **can** be set in [vkCmdBeginQuery](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginQuery.html)::`flags`, specifying constraints on the types of queries that **can** be performed, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkQueryControlFlagBits {
    VK_QUERY_CONTROL_PRECISE_BIT = 0x00000001,
} VkQueryControlFlagBits;
```

## Description

- [VK\_QUERY\_CONTROL\_PRECISE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryControlFlagBits.html) specifies the precision of [occlusion queries](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-occlusion).

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkQueryControlFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryControlFlags.html)
