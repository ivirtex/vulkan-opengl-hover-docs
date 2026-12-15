[**vkGetQueueCheckpointData2NV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetQueueCheckpointData2NV.html) — Retrieve diagnostic checkpoint data

If the device encounters an error during execution, the implementation will return a [VK\_ERROR\_DEVICE\_LOST](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) error to the application at some point during host execution. When this happens, the application **can** call [vkGetQueueCheckpointData2NV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetQueueCheckpointData2NV.html) to retrieve information on the most recent diagnostic checkpoints that were executed by the device.

```c
// Provided by VK_NV_device_diagnostic_checkpoints with VK_VERSION_1_3 or VK_KHR_synchronization2
void vkGetQueueCheckpointData2NV(
    VkQueue queue,
    uint32_t* pCheckpointDataCount,
    VkCheckpointData2NV* pCheckpointData);
```

## Parameters

- `queue` is the [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html) object the caller would like to retrieve checkpoint data for.
- `pCheckpointDataCount` is a pointer to an integer related to the number of checkpoint markers available or queried, as described below.
- `pCheckpointData` is either `NULL` or a pointer to an array of `VkCheckpointData2NV` structures.

## Description

If `pCheckpointData` is `NULL`, then the number of checkpoint markers available is returned in `pCheckpointDataCount`. Otherwise, `pCheckpointDataCount` **must** point to a variable set by the application to the number of elements in the `pCheckpointData` array, and on return the variable is overwritten with the number of structures actually written to `pCheckpointData`.

If `pCheckpointDataCount` is less than the number of checkpoint markers available, at most `pCheckpointDataCount` structures will be written.

### Valid Usage

- The device that `queue` belongs to **must** be in the lost state

## See Also

[VK\_KHR\_synchronization2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_synchronization2.html), [VK\_NV\_device\_diagnostic\_checkpoints](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_diagnostic_checkpoints.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkCheckpointData2NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCheckpointData2NV.html), [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html)
