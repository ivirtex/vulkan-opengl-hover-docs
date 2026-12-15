[**vkGetQueueCheckpointDataNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetQueueCheckpointDataNV.html) — Retrieve diagnostic checkpoint data

If the device encounters an error during execution, the implementation will return a [VK\_ERROR\_DEVICE\_LOST](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) error to the application at a certain point during host execution. When this happens, the application **can** call [vkGetQueueCheckpointDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetQueueCheckpointDataNV.html) to retrieve information on the most recent diagnostic checkpoints that were executed by the device.

```c
// Provided by VK_NV_device_diagnostic_checkpoints
void vkGetQueueCheckpointDataNV(
    VkQueue queue,
    uint32_t* pCheckpointDataCount,
    VkCheckpointDataNV* pCheckpointData);
```

## Parameters

- `queue` is the [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html) object the caller would like to retrieve checkpoint data for.
- `pCheckpointDataCount` is a pointer to an integer related to the number of checkpoint markers available or queried, as described below.
- `pCheckpointData` is either `NULL` or a pointer to an array of `VkCheckpointDataNV` structures.

## Description

If `pCheckpointData` is `NULL`, then the number of checkpoint markers available is returned in `pCheckpointDataCount`.

Otherwise, `pCheckpointDataCount` **must** point to a variable set by the application to the number of elements in the `pCheckpointData` array, and on return the variable is overwritten with the number of structures actually written to `pCheckpointData`.

If `pCheckpointDataCount` is less than the number of checkpoint markers available, at most `pCheckpointDataCount` structures will be written.

### Valid Usage

- The device that `queue` belongs to **must** be in the lost state

## See Also

[VK\_NV\_device\_diagnostic\_checkpoints](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_diagnostic_checkpoints.html), [VkCheckpointDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCheckpointDataNV.html), [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html)
