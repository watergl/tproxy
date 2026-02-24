#!/bin/bash -ex

NS_CLIENT="nsclient"
NS_SERVER="nsserver"
BR_TPROXY="brtproxy"

ip netns del ${NS_CLIENT}
ip netns del ${NS_SERVER}
ip link set dev ${BR_TPROXY} down
brctl delbr ${BR_TPROXY}
