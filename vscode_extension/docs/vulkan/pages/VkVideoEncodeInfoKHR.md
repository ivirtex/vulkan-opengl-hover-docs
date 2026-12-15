[**VkVideoEncodeInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html) — Structure specifying video encode parameters

The `VkVideoEncodeInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_queue
typedef struct VkVideoEncodeInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkVideoEncodeFlagsKHR flags;
    VkBuffer dstBuffer;
    VkDeviceSize dstBufferOffset;
    VkDeviceSize dstBufferRange;
    VkVideoPictureResourceInfoKHR srcPictureResource;
    const VkVideoReferenceSlotInfoKHR* pSetupReferenceSlot;
    uint32_t referenceSlotCount;
    const VkVideoReferenceSlotInfoKHR* pReferenceSlots;
    uint32_t precedingExternallyEncodedBytes;
} VkVideoEncodeInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkVideoEncodeFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFlagBitsKHR.html) indicating video encode command flags.
- `dstBuffer` is the destination video bitstream buffer to write the encoded bitstream to.
- `dstBufferOffset` is the starting offset in bytes from the start of `dstBuffer` to write the encoded bitstream to.
- `dstBufferRange` is the maximum bitstream size in bytes that **can** be written to `dstBuffer`, starting from `dstBufferOffset`.
- `srcPictureResource` is the video picture resource to use as the [encode input picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-input-picture).
- `pSetupReferenceSlot` is `NULL` or a pointer to a [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html) structure specifying the [reconstructed picture information](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-reconstructed-picture-info).
- `referenceSlotCount` is the number of elements in the `pReferenceSlots` array.
- `pReferenceSlots` is `NULL` or a pointer to an array of [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html) structures describing the DPB slots and corresponding [reference picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reference-picture) resources to use in this video encode operation (the set of [active reference pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#active-reference-pictures)).
- `precedingExternallyEncodedBytes` is the number of bytes externally encoded by the application to the video bitstream and is used to update the internal state of the implementation’s [rate control](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-control) algorithm to account for the bitrate budget consumed by these externally encoded bytes.

### Valid Usage

- `dstBuffer` **must** have been created with the [VK\_BUFFER\_USAGE\_VIDEO\_ENCODE\_DST\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage flag set
- `dstBufferOffset` **must** be less than the size of `dstBuffer`
- `dstBufferRange` **must** be less than or equal to the size of `dstBuffer` minus `dstBufferOffset`
- If `pSetupReferenceSlot` is not `NULL`, then its `slotIndex` member **must** not be negative
- If `pSetupReferenceSlot` is not `NULL`, then its `pPictureResource` **must** not be `NULL`
- The `slotIndex` member of each element of `pReferenceSlots` **must** not be negative
- The `pPictureResource` member of each element of `pReferenceSlots` **must** not be `NULL`

## See Also

[VK\_KHR\_video\_encode\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_queue.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFlagsKHR.html), [VkVideoPictureResourceInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoPictureResourceInfoKHR.html), [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html), [vkCmdEncodeVideoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEncodeVideoKHR.html)
