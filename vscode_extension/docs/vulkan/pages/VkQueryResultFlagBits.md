[**VkQueryResultFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) — Bitmask specifying how and when query results are returned

Bits which **can** be set in [vkGetQueryPoolResults](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetQueryPoolResults.html)::`flags` and [vkCmdCopyQueryPoolResults](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyQueryPoolResults.html)::`flags`, specifying how and when results are returned, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkQueryResultFlagBits {
    VK_QUERY_RESULT_64_BIT = 0x00000001,
    VK_QUERY_RESULT_WAIT_BIT = 0x00000002,
    VK_QUERY_RESULT_WITH_AVAILABILITY_BIT = 0x00000004,
    VK_QUERY_RESULT_PARTIAL_BIT = 0x00000008,
  // Provided by VK_KHR_video_queue
    VK_QUERY_RESULT_WITH_STATUS_BIT_KHR = 0x00000010,
} VkQueryResultFlagBits;
```

## Description

- [VK\_QUERY\_RESULT\_64\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) specifies the results will be written as an array of 64-bit unsigned integer values. If this bit is not set, the results will be written as an array of 32-bit unsigned integer values.
- [VK\_QUERY\_RESULT\_WAIT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) specifies that Vulkan will wait for each query’s status to become available before retrieving its results.
- [VK\_QUERY\_RESULT\_WITH\_AVAILABILITY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) specifies that the availability status accompanies the results.
- [VK\_QUERY\_RESULT\_PARTIAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) specifies that returning partial results is acceptable.
- [VK\_QUERY\_RESULT\_WITH\_STATUS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) specifies that the last value returned in the query is a [VkQueryResultStatusKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultStatusKHR.html) value. See [result status query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-result-status-only) for information on how an application can determine whether the use of this flag bit is supported.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkQueryResultFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlags.html)
