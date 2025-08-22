#!/bin/bash

pid=$(ps -aex | grep yarn | awk 'NR==1{print $1;}' | tr -d "\n")
ps -o pid,%mem,vsz,rss -p "$pid"
