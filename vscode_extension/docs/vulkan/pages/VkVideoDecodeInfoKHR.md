[**VkVideoDecodeInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeInfoKHR.html) — Structure specifying video decode parameters

The `VkVideoDecodeInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_decode_queue
typedef struct VkVideoDecodeInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkVideoDecodeFlagsKHR flags;
    VkBuffer srcBuffer;
    VkDeviceSize srcBufferOffset;
    VkDeviceSize srcBufferRange;
    VkVideoPictureResourceInfoKHR dstPictureResource;
    const VkVideoReferenceSlotInfoKHR* pSetupReferenceSlot;
    uint32_t referenceSlotCount;
    const VkVideoReferenceSlotInfoKHR* pReferenceSlots;
} VkVideoDecodeInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `srcBuffer` is the source video bitstream buffer to read the encoded bitstream from.
- `srcBufferOffset` is the starting offset in bytes from the start of `srcBuffer` to read the encoded bitstream from.
- `srcBufferRange` is the size in bytes of the encoded bitstream to decode from `srcBuffer`, starting from `srcBufferOffset`.
- `dstPictureResource` is the video picture resource to use as the [decode output picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-output-picture).
- `pSetupReferenceSlot` is `NULL` or a pointer to a [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html) structure specifying the [reconstructed picture information](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-reconstructed-picture-info).
- `referenceSlotCount` is the number of elements in the `pReferenceSlots` array.
- `pReferenceSlots` is `NULL` or a pointer to an array of [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html) structures describing the DPB slots and corresponding [reference picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reference-picture) resources to use in this video decode operation (the set of [active reference pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#active-reference-pictures)).

### Valid Usage

- `srcBuffer` **must** have been created with the [VK\_BUFFER\_USAGE\_VIDEO\_DECODE\_SRC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage flag set
- `srcBufferOffset` **must** be less than the size of `srcBuffer`
- `srcBufferRange` **must** be less than or equal to the size of `srcBuffer` minus `srcBufferOffset`
- If `pSetupReferenceSlot` is not `NULL`, then its `slotIndex` member **must** not be negative
- If `pSetupReferenceSlot` is not `NULL`, then its `pPictureResource` **must** not be `NULL`
- The `slotIndex` member of each element of `pReferenceSlots` **must** not be negative
- The `pPictureResource` member of each element of `pReferenceSlots` **must** not be `NULL`

## See Also

[VK\_KHR\_video\_decode\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_decode_queue.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoDecodeFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeFlagsKHR.html), [VkVideoPictureResourceInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoPictureResourceInfoKHR.html), [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html), [vkCmdDecodeVideoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecodeVideoKHR.html)
