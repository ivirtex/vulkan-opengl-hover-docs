[**VkQueryResultStatusKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultStatusKHR.html) — Specific status codes for operations

Specific status codes that **can** be returned from a query are:

```c
// Provided by VK_KHR_video_queue
typedef enum VkQueryResultStatusKHR {
    VK_QUERY_RESULT_STATUS_ERROR_KHR = -1,
    VK_QUERY_RESULT_STATUS_NOT_READY_KHR = 0,
    VK_QUERY_RESULT_STATUS_COMPLETE_KHR = 1,
  // Provided by VK_KHR_video_encode_queue
    VK_QUERY_RESULT_STATUS_INSUFFICIENT_BITSTREAM_BUFFER_RANGE_KHR = -1000299000,
} VkQueryResultStatusKHR;
```

## Description

- [VK\_QUERY\_RESULT\_STATUS\_NOT\_READY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultStatusKHR.html) specifies that the query result is not yet available.
- [VK\_QUERY\_RESULT\_STATUS\_ERROR\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultStatusKHR.html) specifies that operations did not complete successfully.
- [VK\_QUERY\_RESULT\_STATUS\_COMPLETE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultStatusKHR.html) specifies that operations completed successfully and the query result is available.
- [VK\_QUERY\_RESULT\_STATUS\_INSUFFICIENT\_BITSTREAM\_BUFFER\_RANGE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultStatusKHR.html) specifies that a video encode operation did not complete successfully due to the destination video bitstream buffer range not being sufficiently large to fit the encoded bitstream data.

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html)
