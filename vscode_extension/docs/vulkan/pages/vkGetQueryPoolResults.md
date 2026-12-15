[**vkGetQueryPoolResults**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetQueryPoolResults.html) — Copy results of queries in a query pool to a host memory region

To retrieve status and results for a set of queries, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkGetQueryPoolResults(
    VkDevice device,
    VkQueryPool queryPool,
    uint32_t firstQuery,
    uint32_t queryCount,
    size_t dataSize,
    void* pData,
    VkDeviceSize stride,
    VkQueryResultFlags flags);
```

## Parameters

- `device` is the logical device that owns the query pool.
- `queryPool` is the query pool managing the queries containing the desired results.
- `firstQuery` is the initial query index.
- `queryCount` is the number of queries to read.
- `dataSize` is the size in bytes of the buffer pointed to by `pData`.
- `pData` is a pointer to an application-allocated buffer where the results will be written.
- `stride` is the stride in bytes between results for individual queries within `pData`.
- `flags` is a bitmask of [VkQueryResultFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) specifying how and when results are returned.

## Description

Any results written for a query are written according to [a layout dependent on the query type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-operation-memorylayout).

If no bits are set in `flags`, and all requested queries are in the available state, results are written as an array of 32-bit unsigned integer values. Behavior when not all queries are available is described [below](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-wait-bit-not-set).

If [VK\_QUERY\_RESULT\_WITH\_AVAILABILITY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) is set, results for all queries in `queryPool` identified by `firstQuery` and `queryCount` are copied to `pData`, along with an extra availability or status value written directly after the results of each query and interpreted as an unsigned integer. A value of zero indicates that the results are not yet available, otherwise the query is complete and results are available. The size of the availability or status values is 64 bits if [VK\_QUERY\_RESULT\_64\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) is set in `flags`. Otherwise, it is 32 bits.

If [VK\_QUERY\_RESULT\_WITH\_STATUS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) is set, results for all queries in `queryPool` identified by `firstQuery` and `queryCount` are copied to `pData`, along with an extra status value written directly after the results of each query and interpreted as a signed integer. A value of zero indicates that the results are not yet available. Positive values indicate that the operations within the query completed successfully, and the query results are valid. Negative values indicate that the operations within the query completed unsuccessfully.

[VkQueryResultStatusKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultStatusKHR.html) defines specific meaning for values returned here, though implementations are free to return other values.

If the status value written is negative, indicating that the operations within the query completed unsuccessfully, then all other results written by this command are [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) unless otherwise specified for any of the results of the used query type.

> If [VK\_QUERY\_RESULT\_WITH\_AVAILABILITY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) or [VK\_QUERY\_RESULT\_WITH\_STATUS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) is set, the layout of data in the buffer is a *(result,availability)* or *(result,status)* pair for each query returned, and `stride` is the stride between each pair.

Results for any available query written by this command are final and represent the final result of the query. If [VK\_QUERY\_RESULT\_PARTIAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) is set, then for any query that is unavailable, an intermediate result between zero and the final result value is written for that query. Otherwise, any result written by this command is [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).

If [VK\_QUERY\_RESULT\_64\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) is set, results and, if returned, availability or status values for all queries are written as an array of 64-bit values. If the `queryPool` was created with [VK\_QUERY\_TYPE\_PERFORMANCE\_QUERY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html), results for each query are written as an array of the type indicated by [VkPerformanceCounterKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterKHR.html)::`storage` for the counter being queried. Otherwise, results and availability or status values are written as an array of 32-bit values. If an unsigned integer query’s value overflows the result type, the value **may** either wrap or saturate. If the [`maintenance7`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance7) feature is enabled, for an unsigned integer query, the 32-bit result value **must** be equal to the 32 least significant bits of the equivalent 64-bit result value. If a signed integer query’s value overflows the result type, the value is [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison). If a floating-point query’s value is not representable as the result type, the value is [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).

If [VK\_QUERY\_RESULT\_WAIT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) is set, this command defines an execution dependency with any earlier commands that write one of the identified queries. The first [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) includes all instances of [vkCmdEndQuery](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndQuery.html), [vkCmdEndQueryIndexedEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndQueryIndexedEXT.html), [vkCmdWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesKHR.html), [vkCmdWriteAccelerationStructuresPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesNV.html), [vkCmdWriteMicromapsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteMicromapsPropertiesEXT.html), [vkCmdWriteTimestamp2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteTimestamp2.html), and [vkCmdWriteTimestamp](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteTimestamp.html) that reference any query in `queryPool` indicated by `firstQuery` and `queryCount`. The second [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) includes the host operations of this command.

If [VK\_QUERY\_RESULT\_WAIT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) is not set, `vkGetQueryPoolResults` **may** return [VK\_NOT\_READY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) if there are queries in the unavailable state.

> Applications **must** take care to ensure that use of the [VK\_QUERY\_RESULT\_WAIT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) bit has the desired effect.
>
> For example, if a query has been used previously and a command buffer records the commands `vkCmdResetQueryPool`, `vkCmdBeginQuery`, and `vkCmdEndQuery` for that query, then the query will remain in the available state until `vkResetQueryPool` is called or the `vkCmdResetQueryPool` command executes on a queue. Applications **can** use fences or events to ensure that a query has already been reset before checking for its results or availability status. Otherwise, a stale value could be returned from a previous use of the query.
>
> The above also applies when [VK\_QUERY\_RESULT\_WAIT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) is used in combination with [VK\_QUERY\_RESULT\_WITH\_AVAILABILITY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html). In this case, the returned availability status **may** reflect the result of a previous use of the query unless `vkResetQueryPool` is called or the `vkCmdResetQueryPool` command has been executed since the last use of the query.
>
> A similar situation can arise with the [VK\_QUERY\_RESULT\_WITH\_STATUS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) flag.

> Applications **can** double-buffer query pool usage, with a pool per frame, and reset queries at the end of the frame in which they are read.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetQueryPoolResults.html#_description)

### Return Codes

On success, this command returns

`VK_NOT_READY`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_DEVICE_LOST`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkQueryPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPool.html), [VkQueryResultFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlags.html)
